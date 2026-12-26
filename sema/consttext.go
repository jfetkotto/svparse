package sema

import (
	"math"
	"math/bits"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/svint"
)

// A constant string is its text. LRM 6.16 gives a string "arbitrary length",
// and 5.9 a string literal no predefined limit, so the width of the widest
// svint.Value, 128 KiB of text, is no limit of a string: it matters only where
// text is used as an integral value.

// maxConstText bounds the characters of one constant string, at 2 MiB: 2^24
// bits, about the widest integral value slang computes with. The length is
// checked before the text is built, so that neither "s = {s, s}" in a loop nor
// a huge multiplier takes the memory. A longer one is reported as a limit of
// this tool, citing no clause.
const maxConstText = 1 << 21

// maxIntText is the longest text that has an integral value here.
const maxIntText = svint.MaxWidth / 8

// shortType is a type in which x op y gives the value it has in t, which is
// overWide, extended with its sign, so nothing carries far past the operands. If
// t is unsigned it makes them so, as they then extend with zeros (LRM 11.8.2).
// Nil if there is none.
func shortType(op string, t Type, x, y *Const) Type {
	if x.Kind != ConstInt || y.Kind != ConstInt {
		return nil
	}
	if !IsSigned(t) {
		x.Int, y.Int = x.Int.AsUnsigned(), y.Int.AsUnsigned()
	}
	w := max(x.Int.Width(), y.Int.Width())
	switch op {
	case "**":
		return nil
	case ">>":
		if x.Int.Signed() && x.Int.Bit(x.Int.Width()-1) != svint.Bit0 {
			return nil // the zeros come in far above
		}
	case "<<", "<<<":
		n, ok := y.Int.AsUnsigned().Uint64()
		if !ok || n > maxWidth/4 {
			return nil
		}
		w += int(n)
	}
	if w > maxWidth/4 {
		return nil
	}
	return intT(2*w+1, true, true)
}

// maxHeldText bounds the text one evaluation holds at a time, in its variables,
// elements and arguments, in characters: each string is within maxConstText, but
// an array can have a million elements.
const maxHeldText = 256 << 20

// maxParamText bounds the text in the values of parameters that are kept when
// their evaluation is over, in characters: those of a design together (see
// Env.Texts), and those of a Model. Only values that take more than maxLooseText
// characters to work out are counted: the number of others bounds them.
const maxParamText = 512 << 20

// maxLooseText is the text an evaluation makes without its being counted.
const maxLooseText = 16 << 10

// textPerStep is the text copied or compared for the price of one step of the
// budget (Env.MaxSteps), so that a loop over long strings ends as soon as any
// other. bytePerStep is the same for work done a character at a time.
const (
	textPerStep = 4096
	bytePerStep = 256
)

// maxKeptInt is the longest string that keeps its integral form in Const.Int,
// for users of that field. Nothing here reads it, and it takes twice the memory
// of the text.
const maxKeptInt = 4096

// strConst is the value s of type string.
func strConst(s string) Const {
	c := Const{Kind: ConstString, Str: s}
	if len(s) <= maxKeptInt {
		c.Int = svint.FromString(s)
	}
	return c
}

// wideInt is the value v as one of the type t, which is overWide, extended with
// its sign if signed is set and with zeros otherwise. Zeros are left out, as
// Int then extends with them wherever it is read; ones make the value text, as
// they are characters of it.
func (b *binder) wideInt(v svint.Value, t Type, signed bool) Const {
	if !signed {
		v = v.AsUnsigned()
	}
	if !v.IsKnown() && !IsFourState(t) {
		v = twoState(v.Resize(maxWidth))
	}
	if v.Signed() && v.Bit(v.Width()-1) != svint.Bit0 {
		n := widthOf(t) / 8
		if bs, ok := v.Resize((v.Width() + 7) / 8 * 8).Bytes(); ok && n <= maxConstText {
			b.madeText(n)
			return wideConst(strings.Repeat("\xff", n-len(bs)) + string(bs))
		}
		return Const{Kind: ConstInt, Int: v.Resize(maxWidth), wide: true}
	}
	return Const{Kind: ConstInt, Int: v.AsUnsigned(), wide: true}
}

// wideConst is the value of integral type with the characters s, of a string
// literal or a concatenation of them, that no svint.Value is wide enough for. It
// can become a string or be truncated to a narrower type (LRM 5.9, 6.16), and
// nothing else: see binder.eval.
func wideConst(s string) Const { return Const{Kind: ConstString, Str: s, wide: true} }

// overWide reports whether t is an integral type no svint.Value is wide enough
// for, which only a string literal and what is made of them has.
func overWide(t Type) bool {
	i, ok := t.(*Integral)
	return ok && i.HasRange && i.Range.Size() > maxWidth
}

// stringOf is the text of c, an integral or string constant, as a value of type
// string: without its "\0" characters, which a string does not hold (LRM 6.16).
func stringOf(c Const) string {
	if c.Kind == ConstInt {
		s, _ := c.Int.Text()
		return s
	}
	if c.wide {
		return strings.ReplaceAll(c.Str, "\x00", "")
	}
	return c.Str
}

// textBits is the value of the characters s in w bits: the last ones that fit
// (LRM 5.9).
func textBits(s string, w int) svint.Value {
	if n := (w + 7) / 8; len(s) > n {
		s = s[len(s)-n:]
	}
	return svint.FromString(s).Resize(w)
}

// textReal is the value of the characters s, read as an integer, as a real.
func textReal(s string) float64 {
	if s = strings.TrimLeft(s, "\x00"); len(s) > maxIntText {
		return math.Inf(1) // 2^1024 is past the largest real
	}
	f, _ := svint.FromString(s).Float64()
	return f
}

// textTooLong reports whether a string of n characters, about to be made at at,
// is longer than this tool evaluates, and refuses the expression then.
func (b *binder) textTooLong(at ast.Expr, n int) bool {
	if b.tooLong(n) {
		return true
	}
	if t := b.environment().Texts; n > maxLooseText && t != nil && t.told.Load() {
		b.noValue() // there is no room, as reported: do not make more to find out again
		return true
	}
	if n <= maxConstText {
		return false
	}
	b.textLimit(at, "a constant string of more than %d characters is longer than svparse evaluates", maxConstText)
	return true
}

// noIntegral refuses at, which needs an integral value wider than any there is
// here.
func (b *binder) noIntegral(at ast.Expr) (Const, bool) {
	return b.textLimit(at, "an integral value is needed here that is wider than the %d bits svparse computes with", maxWidth)
}

func (b *binder) textLimit(at ast.Expr, format string, args ...any) (Const, bool) {
	var pos ast.Position
	if at != nil {
		pos = at.Pos()
	}
	b.errorf(diag.CodeConstantLimit, "", pos, format, args...)
	b.refuse()
	return Const{}, false
}

// textRun is what one evaluation does with strings. Few do anything, so an Env
// has it on the side.
type textRun struct {
	// made adds up the characters of the strings made since those held were last
	// counted, those among them (see binder.holdsText), and entry is what it
	// was when the outermost evaluation began (see Env.nest).
	made, entry int
	// filling holds the lists of values being worked out (see binder.fill).
	filling []*[]Const
	// refused holds the parameters whose value the evaluation refused (see
	// binder.eval), which it then does not work out again: each of "{B, B}"
	// would, and so on up a chain of them.
	refused map[*Symbol]bool
}

func (env *Env) textRun() *textRun {
	if env.text == nil {
		env.text = &textRun{}
	}
	return env.text
}

// madeText counts a string of n characters just made against the bounds on the
// evaluation. The next expression evaluated checks them (see binder.evalIn).
func (b *binder) madeText(n int) {
	env := b.environment()
	env.steps += n / textPerStep
	env.textRun().made += n
}

// concatText joins the operands of a concatenation or replication that is
// evaluated as text, checking the length before joining them. string says that
// its type is string, so that each operand is converted to one first (LRM
// 11.4.12.2); otherwise it is an integral value, whose "\0" characters count.
func (b *binder) concatText(at ast.Expr, elems []BoundExpr, isString bool) (string, bool) {
	parts := make([]string, 0, len(elems))
	total := 0
	for i, el := range elems {
		if r, ok := el.(*BReplicate); ok && r.Zero {
			continue // no bits (LRM 11.4.12.1)
		}
		c, ok := b.evalText(el)
		if !ok {
			b.alsoEval(elems[i+1:]...)
			return "", false
		}
		var s string
		switch {
		case c.Kind == ConstReal:
			_, ok := b.notConst("11.4.12", at, "a real cannot be concatenated")
			return "", ok
		case isString:
			s = stringOf(c)
		case c.Kind == ConstInt:
			bs, known := c.Int.Bytes()
			if !known {
				_, ok := b.noIntegral(at)
				return "", ok
			}
			s = string(bs)
		default:
			s = c.Str
		}
		pad := 0 // a branch of "?:" may be narrower than the type of the whole
		if !isString {
			pad = max(widthOf(el.Type())/8-len(s), 0)
		}
		total += len(s) + pad
		if b.textTooLong(at, total) {
			b.alsoEval(elems[i+1:]...)
			return "", false
		}
		if pad > 0 {
			s = strings.Repeat("\x00", pad) + s
		}
		parts = append(parts, s)
	}
	if len(parts) == 1 {
		return parts[0], true
	}
	b.madeText(total)
	return strings.Join(parts, ""), true
}

// textConst is the value of type t with the characters s, t being string or
// integral.
func textConst(s string, t Type) Const {
	switch {
	case Resolve(t) == String:
		return strConst(s)
	case len(s) > maxIntText:
		return wideConst(s)
	}
	return intConst(svint.FromString(s))
}

// holdsText checks the text the evaluation holds against maxHeldText, once it
// has made as much again. Most of what a loop makes is replaced soon, so what is
// still held is counted then, from the variables of every running function on.
func (b *binder) holdsText(at ast.Expr) bool {
	env := b.environment()
	h := heldText{seen: map[unsafe.Pointer]bool{}}
	h.env(env)
	for it := env.cur; it != nil; it = it.caller {
		h.env(it.env)
		h.vars(it.vars)
		h.add(it.ret, 0)
		h.object(it.this)
	}
	t := env.textRun()
	for _, list := range t.filling {
		h.list(*list, 0)
	}
	h.rest()
	env.steps += len(h.seen) / 4 // this walk is work too
	t.made = h.n
	if h.n <= maxHeldText {
		return true
	}
	env.limit = true
	b.textLimit(at, "constant evaluation holds strings of more than %d Mi characters together", maxHeldText>>20)
	return false
}

// fill notes that the values of list are being worked out one by one, for
// holdsText to find, until the function it returns is called.
func (b *binder) fill(list *[]Const) func() {
	t := b.environment().textRun()
	t.filling = append(t.filling, list)
	return func() { t.filling = t.filling[:len(t.filling)-1] }
}

// heldText adds up the text that is reachable, each string once.
type heldText struct {
	n    int
	seen map[unsafe.Pointer]bool
	// objects are those found and not yet looked into: a list of them linked by
	// their handles can be of any length.
	objects []*object
}

func (h *heldText) first(p unsafe.Pointer) bool {
	if h.seen[p] {
		return false
	}
	h.seen[p] = true
	return true
}

func (h *heldText) env(env *Env) {
	if env == nil || !h.first(unsafe.Pointer(env)) {
		return
	}
	env.memo = nil // only saves time, and holds arguments and results
	h.vars(env.Vars)
	h.vars(env.statics)
}

func (h *heldText) vars(vars map[*Symbol]Const) {
	for _, c := range vars {
		h.add(c, 0)
	}
}

func (h *heldText) list(cs []Const, depth int) {
	if len(cs) == 0 || !h.first(unsafe.Pointer(&cs[0])) {
		return
	}
	for _, c := range cs {
		h.add(c, depth)
	}
}

func (h *heldText) object(o *object) {
	if o != nil && h.first(unsafe.Pointer(o)) {
		h.objects = append(h.objects, o)
	}
}

// rest looks into the objects found.
func (h *heldText) rest() {
	for len(h.objects) > 0 {
		o := h.objects[len(h.objects)-1]
		h.objects = h.objects[:len(h.objects)-1]
		for _, c := range o.fields {
			h.add(c, 0)
		}
	}
}

func (h *heldText) add(c Const, depth int) {
	switch {
	case depth > maxDepth:
	case c.Kind == ConstString:
		if c.Str != "" && h.first(unsafe.Pointer(unsafe.StringData(c.Str))) {
			h.n += len(c.Str)
		}
	case c.Kind == ConstObject:
		h.object(c.obj)
	default:
		h.list(c.Elems, depth+1)
		h.list(c.Keys, depth+1)
	}
}

// textIn is the number of characters in the strings of c.
func textIn(c Const) int {
	h := heldText{seen: map[unsafe.Pointer]bool{}}
	h.add(c, 0)
	return h.n
}

// ParamTexts adds up the long strings that parameters hold, against
// maxParamText. The zero value is ready to use, by several goroutines.
type ParamTexts struct {
	n    atomic.Int64
	told atomic.Bool
}

// hold counts n more characters, or reports that they are too many.
func (t *ParamTexts) hold(n int) bool {
	if t.n.Add(int64(n)) <= maxParamText {
		return true
	}
	t.n.Add(-int64(n))
	return false
}

// keepText is the number of characters in the strings of c, the value at of a
// parameter. If the design has no room for them, it refuses c. That is reported
// once: the parameters after it are as likely refused.
func (b *binder) keepText(at ast.Expr, c Const) (int, bool) {
	env := b.environment()
	if env.text == nil || env.text.made <= env.text.entry+maxLooseText {
		return 0, true
	}
	long := textIn(c)
	if env.Texts == nil || env.Texts.hold(long) {
		return long, true
	}
	if env.Texts.told.Swap(true) {
		b.noValue()
	} else {
		b.textLimit(at, "the string parameters of this design have more than %d Mi characters together", maxParamText>>20)
	}
	return 0, false
}

// keepParam puts the value c of sym, with long characters in its strings, in
// cache, one of the Model's, unless they are too many: it is then worked out
// again in each environment.
func (m *Model) keepParam(cache *sync.Map, sym *Symbol, c Const, long int) {
	if !m.texts.hold(long) {
		return
	}
	if _, kept := cache.LoadOrStore(sym, c); kept {
		m.texts.n.Add(-int64(long))
	}
}

// orderWork is the steps that comparing the strings among cs with each other
// takes, as sorting them does.
func orderWork(cs []Const) int {
	n := 0
	for _, c := range cs {
		n += len(c.Str) / textPerStep
	}
	return n * bits.Len(uint(len(cs)))
}

// spend counts n steps of work against the budget of the evaluation, before
// that work is done, and reports the limit if they do not fit.
func (b *binder) spend(at ast.Node, n int) bool {
	env := b.environment()
	if env.limit {
		return false
	}
	env.steps += n
	if env.steps > env.MaxSteps {
		env.limit = true
		var pos ast.Position
		if at != nil {
			pos = at.Pos()
		}
		b.errorf(diag.CodeConstantLimit, "", pos, "constant evaluation exceeded %d steps", env.MaxSteps)
		return false
	}
	return true
}
