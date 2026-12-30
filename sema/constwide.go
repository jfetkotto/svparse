package sema

import (
	"math"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/svint"
)

// A value of a type that is overWide is its text (see wideConst), or a
// ConstInt whose Int holds its low bits: all those above repeat the top one of
// Int, whether or not the type is signed, and Int is signed if the type is. So
// 5 and all ones are short in it, and what "0 ? {200000{8'h41}} : -1" gives is
// exact. An operation on such values is that of the ordinary code, at a width
// that holds its operands and result (see binder.wideBinary); where the result
// depends on how many bits the type has, there is none here (see noIntegral).

// wideConst is the value of integral type with the characters s, of a string
// literal or a concatenation of them, that no svint.Value is wide enough for.
// Its type is unsigned.
func wideConst(s string) Const { return Const{Kind: ConstString, Str: s, wide: int32(len(s))} }

// overWide reports whether t is an integral type no svint.Value is wide enough
// for, which only a string literal and what is made of them has.
func overWide(t Type) bool {
	i, ok := t.(*Integral)
	return ok && i.HasRange && i.Range.Size() > maxWidth
}

func topBit(v svint.Value) svint.Bit { return v.Bit(v.Width() - 1) }

// repeatTop is v in w bits, extended with its top bit, and signed as v is.
func repeatTop(v svint.Value, w int) svint.Value {
	return withSign(v.AsSigned().Resize(w), v.Signed())
}

// numeral reports whether Int alone says which number c is: not if c is wide
// and unsigned, and Int stands for bits set, or unknown, up to the top.
func (c *Const) numeral() bool {
	return c.wide == 0 || c.Kind == ConstInt && (c.Int.Signed() || topBit(c.Int) == svint.Bit0)
}

// shorten makes a ConstInt of a wide text, if what is left of it without the
// characters that repeat its top bit fits one.
func (b *binder) shorten(c Const) (Const, bool) {
	if c.wide == 0 || c.Kind == ConstInt {
		return c, true
	}
	s := c.Str
	for len(s) > 1 && (s[0] == 0 && s[1] < 0x80 || s[0] == 0xff && s[1] >= 0x80) {
		s = s[1:]
	}
	b.environment().steps += (len(c.Str) - len(s)) / bytePerStep
	if len(s) > maxIntText {
		return Const{}, false
	}
	return Const{Kind: ConstInt, Int: svint.FromString(s).AsUnsigned(), wide: c.wide}, true
}

// wideAs is the value c of be, which is wide, if mode allows it.
func (b *binder) wideAs(be BoundExpr, c Const, mode wideMode) (Const, bool) {
	if mode == wideShort {
		if short, ok := b.shorten(c); ok {
			return short, true
		}
	}
	return b.noIntegral(be.Source())
}

// widen converts c, a value at gives to an expression of the type t, which is
// overWide, by the rule for an operand: it is extended with its sign if t is
// signed, else with zeros (LRM 11.8.2).
func (b *binder) widen(at ast.Expr, c Const, t Type) (Const, bool) {
	chars := widthOf(t) / 8
	top := func() bool { return c.Kind == ConstInt && topBit(c.Int) != svint.Bit0 }
	if c.wide != 0 && int(c.wide) < chars && !IsSigned(t) && top() {
		return b.noIntegral(at) // zeros above bits that are not kept
	}
	c = b.conv(c, t)
	if chars > maxConstText && (c.Kind == ConstString || top()) {
		return b.noIntegral(at) // more characters than a string may have
	}
	return c, true
}

// convWide is conv to a type that is overWide (see widen).
func convWide(c Const, t Type) Const {
	chars := int32(widthOf(t) / 8)
	switch c.Kind {
	case ConstString:
		if c.wide == 0 {
			return wideConst(strings.Repeat("\x00", int(chars)-len(c.Str)) + c.Str)
		}
		if n := int(chars) - len(c.Str); n > 0 && chars <= maxConstText {
			c.Str = strings.Repeat("\x00", n) + c.Str
		}
		c.wide = chars
		return c
	case ConstReal:
		c = intConst(svint.FromFloat64(c.Real, 1088, true)) // 2^1024 is past the largest real
	case ConstInt:
		if c.wide == 0 && (!IsSigned(t) || !c.Int.Signed()) && topBit(c.Int) != svint.Bit0 {
			c.Int = c.Int.AsUnsigned().Resize(c.Int.Width() + 1)
		}
	default:
		return c
	}
	if !IsFourState(t) && !c.Int.IsKnown() {
		c.Int = twoState(c.Int)
	}
	c.Int, c.wide = withSign(c.Int, IsSigned(t)), chars
	return c
}

// wideReal is the value of c, which is wide, as a real.
func wideReal(c Const) float64 {
	if c.Kind == ConstString {
		return textReal(c.Str)
	}
	if !c.numeral() && c.Int.IsKnown() {
		return math.Inf(1) // 2^1024 is past the largest real
	}
	f, _ := c.Int.Float64()
	return f
}

// shortrealWideOperand keeps the integer exact until it is rounded to a C
// float (LRM 6.12). An unsigned operand with more than 128 significant bits
// is already beyond the binary32 range.
func shortrealWideOperand(c Const) Const {
	if c.Kind == ConstString {
		s := strings.TrimLeft(c.Str, "\x00")
		if len(s) > 16 {
			return realConst(math.Inf(1))
		}
		if s == "" {
			return realConst(0)
		}
		return intConst(svint.FromString(s))
	}
	if c.Int.Valid() && !c.Int.IsKnown() {
		c.Int = twoState(c.Int) // LRM 6.12.1
	}
	if !c.numeral() {
		return realConst(math.Inf(1))
	}
	return intConst(c.Int)
}

// wideText is the text of c, an integral value, with all its characters if it is
// wide, or false if it has x or z bits.
func wideText(c Const) (string, bool) {
	if c.Kind == ConstString {
		return c.Str, true
	}
	c.Int = caseBits(c)
	bs, ok := repeatTop(c.Int, (c.Int.Width()+7)/8*8).Bytes()
	if !ok {
		return "", false
	}
	fill := "\x00"
	if topBit(c.Int) != svint.Bit0 {
		fill = "\xff"
	}
	return strings.Repeat(fill, max(int(c.wide)-len(bs), 0)) + string(bs), true
}

// wideUnary is "+", "-" or "~" of x in the type of n, which is overWide.
func (b *binder) wideUnary(n *BUnary, x Const) (Const, bool) {
	x, ok := b.widen(n.src, x, n.typ)
	if !ok || x.Kind != ConstInt || x.Int.Width() >= maxWidth {
		return b.noIntegral(n.src)
	}
	x.Int = withSign(unaryOp(n.Op, repeatTop(x.Int, x.Int.Width()+1)), IsSigned(n.typ)) // room for the sign of "-"
	return x, true
}

// wideBinary is an arithmetic, bitwise or shift operation in the type of n,
// which is overWide. In enough bits for its result as a signed number it is
// exact, as the bits above only repeat the top one; what looks at those bits
// for a value that is not a small number is refused.
func (b *binder) wideBinary(n *BBinary, x, y Const) (Const, bool) {
	x, ok := b.widen(n.src, x, n.typ)
	if !ok {
		return Const{}, false
	}
	signed := IsSigned(n.typ)
	shift := shiftOps[n.Op] && n.Op != "**"
	if !shift {
		if y, ok = b.widen(n.src, y, n.typ); !ok {
			return Const{}, false
		}
	}
	if x.Kind != ConstInt || y.Kind != ConstInt {
		return b.noIntegral(n.src)
	}
	low := func(c Const) bool { return topBit(c.Int) == svint.Bit0 }
	w := x.Int.Width() + 1
	switch n.Op {
	case "**":
		return b.noIntegral(n.src)
	case ">>", ">>>":
		if !low(x) && (n.Op == ">>" || !signed) {
			return b.noIntegral(n.src)
		}
	case "<<", "<<<":
		if y.Int.IsKnown() {
			k, ok := y.Int.AsUnsigned().Uint64()
			if !ok || k > maxWidth {
				return b.noIntegral(n.src)
			}
			w += int(k)
		}
	case "*":
		w += y.Int.Width()
	case "/", "%":
		if !signed && !(low(x) && low(y)) {
			return b.noIntegral(n.src)
		}
		w = max(w, y.Int.Width()+1)
	default:
		w = max(w, y.Int.Width()+1)
	}
	if w > maxWidth {
		return b.noIntegral(n.src)
	}
	r := Const{Kind: ConstInt, Int: repeatTop(x.Int, w)}
	if shift {
		if y.wide != 0 && !low(y) {
			return b.noIntegral(n.src)
		}
		y.wide = 0
	} else {
		y = intConst(repeatTop(y.Int, w))
	}
	r, ok = b.binaryOp(n, intT(w, signed, true), &r, &y)
	r.wide = x.wide
	return r, ok
}

// alike gives x and y the same width and sign, those of the type t of a
// comparison, which is overWide, or both branches of a "?:". It compares or
// merges as in all the bits of t.
func (b *binder) alike(at ast.Expr, x, y Const, t Type) (svint.Value, svint.Value, bool) {
	x, ok1 := b.widen(at, x, t)
	if !ok1 {
		return svint.Value{}, svint.Value{}, false
	}
	y, ok2 := b.widen(at, y, t)
	if !ok2 {
		return svint.Value{}, svint.Value{}, false
	}
	if x.Kind != ConstInt || y.Kind != ConstInt {
		b.noIntegral(at)
		return svint.Value{}, svint.Value{}, false
	}
	w := max(x.Int.Width(), y.Int.Width())
	return repeatTop(x.Int, w), repeatTop(y.Int, w), true
}

// CaseEqual compares a and b, integral values, as a case generate does, where x
// and z match themselves (LRM 12.5, 27.5). known is false for other values, and
// for two that cannot be told apart here.
func CaseEqual(a, b Const) (equal, known bool) {
	if a.Kind != ConstInt && a.wide == 0 || b.Kind != ConstInt && b.wide == 0 {
		return false, false
	}
	if a.Kind == ConstInt && b.Kind == ConstInt && (a.wide == b.wide || a.wide == 0 || b.wide == 0 || a.numeral() && b.numeral()) {
		x, y := caseBits(a), caseBits(b)
		w := max(x.Width(), y.Width())
		return svint.CaseEq(repeatTop(x, w), repeatTop(y, w)).Bit(0) == svint.Bit1, true
	}
	x, ok1 := wideText(a)
	y, ok2 := wideText(b)
	if !ok1 && !ok2 {
		return false, false
	}
	return ok1 && ok2 && strings.TrimLeft(x, "\x00") == strings.TrimLeft(y, "\x00"), true
}

// caseBits is Int with a top bit that tells what is above it.
func caseBits(c Const) svint.Value {
	v := c.Int.AsUnsigned()
	if c.wide == 0 {
		v = v.Resize(v.Width() + 1)
	}
	return v
}
