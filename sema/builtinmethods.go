package sema

import (
	"slices"
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/svint"
)

// This file evaluates the built-in methods of strings (LRM 6.16) and enums
// (LRM 6.19.5) at elaboration time. A method that only reads its receiver is a
// constant built-in method call when the receiver and arguments are constant
// (LRM 11.2.1); first, last and num do not read the receiver's value at all,
// so they are constant even on a variable. A constant function may also call
// the methods that change a string held by the function (LRM 13.4.3); those
// run as statements, through interp.setString.

// stringSetters are the string methods that change their receiver (LRM
// 6.16.2, 6.16.11 to 6.16.15).
var stringSetters = map[string]bool{
	"putc": true, "itoa": true, "hextoa": true, "octtoa": true, "bintoa": true, "realtoa": true,
}

// evalValueMethod evaluates a string or enum method call, reporting whether
// the receiver was one of those types at all.
func (b *binder) evalValueMethod(n *BCall) (Const, bool, bool) {
	rt := Resolve(n.Recv.Type())
	if rt == String {
		c, ok := b.evalStringMethod(n)
		return c, ok, true
	}
	if et, isEnum := rt.(*Enum); isEnum {
		c, ok := b.evalEnumMethod(n, et)
		return c, ok, true
	}
	return Const{}, false, false
}

// evalStringMethod evaluates a string method that does not change the
// string (LRM 6.16.1, 6.16.3 to 6.16.10).
func (b *binder) evalStringMethod(n *BCall) (Const, bool) {
	if stringSetters[n.Method] {
		if call, ok := n.src.(*ast.Call); ok && b.effect != nil {
			return b.effect(call)
		}
		return b.notConst("13.4.3", n.src, "%s changes the string, so it can only run as a statement of a constant function", n.Method)
	}
	recv, ok := b.evalText(n.Recv)
	if !ok {
		b.alsoEval(n.Args...)
		return Const{}, false
	}
	s := b.conv(recv, String).Str
	args := make([]Const, len(n.Args))
	for i, a := range n.Args {
		if args[i], ok = b.evalText(a); !ok {
			b.alsoEval(n.Args[i+1:]...)
			return Const{}, false
		}
	}
	intArg := func(i int) (int64, bool) {
		if i >= len(args) {
			return 0, false
		}
		return b.conv(args[i], typeInt).Int.Int64()
	}
	strArg := func(i int) (string, bool) {
		if i >= len(args) {
			return "", false
		}
		return b.conv(args[i], String).Str, true
	}
	// byBytes counts a pass over s, a character at a time.
	byBytes := func() { b.environment().steps += len(s) / bytePerStep }
	mapped := func(f func(byte) byte) (Const, bool) {
		byBytes()
		b.madeText(len(s))
		return strConst(mapBytes(f, s)), true
	}
	int32Const := func(v int64) Const { return intConst(svint.FromInt64(32, v).AsSigned()) }
	switch n.Method {
	case "len":
		return int32Const(int64(len(s))), true
	case "getc":
		i, ok := intArg(0)
		if !ok {
			return b.notConst("6.16", n.src, "the index of getc is not a known integer")
		}
		var c byte
		if i >= 0 && i < int64(len(s)) {
			c = s[i]
		}
		return intConst(svint.FromInt64(8, int64(c)).AsSigned()), true
	case "toupper":
		return mapped(asciiUpper)
	case "tolower":
		return mapped(asciiLower)
	case "compare", "icompare":
		t, ok := strArg(0)
		if !ok {
			return b.notConst("6.16", n.src, "%s needs a string", n.Method)
		}
		if n.Method == "icompare" {
			byBytes()
			s, t = mapBytes(asciiLower, s), mapBytes(asciiLower, t)
		}
		b.environment().steps += min(len(s), len(t)) / textPerStep
		return int32Const(int64(strings.Compare(s, t))), true
	case "substr":
		i, ok1 := intArg(0)
		j, ok2 := intArg(1)
		if !ok1 || !ok2 {
			return b.notConst("6.16", n.src, "the positions of substr are not known integers")
		}
		if i < 0 || j < i || j >= int64(len(s)) {
			return strConst(""), true
		}
		// A copy, not to hold the whole of a long string for a part of it.
		b.madeText(int(j + 1 - i))
		return strConst(strings.Clone(s[i : j+1])), true
	case "atoi", "atohex", "atooct", "atobin":
		byBytes()
		base := map[string]int{"atoi": 10, "atohex": 16, "atooct": 8, "atobin": 2}[n.Method]
		return intConst(svint.FromInt64(32, scanDigits(s, base)).AsSigned()), true
	case "atoreal":
		byBytes()
		return realConst(scanReal(s)), true
	}
	return b.notConst("6.16", n.src, "a call of %q is not a constant expression", n.Method)
}

// mapBytes is s with f of each character. A character is one byte (LRM 6.16).
func mapBytes(f func(byte) byte, s string) string {
	bs := []byte(s)
	for i, c := range bs {
		bs[i] = f(c)
	}
	return string(bs)
}

func asciiUpper(r byte) byte {
	if r >= 'a' && r <= 'z' {
		return r - 'a' + 'A'
	}
	return r
}

func asciiLower(r byte) byte {
	if r >= 'A' && r <= 'Z' {
		return r - 'A' + 'a'
	}
	return r
}

// scanDigits reads the leading digits and underscores of s in base, stopping
// at the first other character, and keeps the low 32 bits (LRM 6.16.9).
func scanDigits(s string, base int) int64 {
	var v uint32
	for _, c := range []byte(s) {
		if c == '_' {
			continue
		}
		d := strings.IndexByte("0123456789abcdef", asciiLower(c))
		if d < 0 || d >= base {
			break
		}
		v = v*uint32(base) + uint32(d)
	}
	return int64(int32(v))
}

// scanReal reads the longest prefix of s that is a real number, or 0 when
// there is none (LRM 6.16.10).
func scanReal(s string) float64 {
	s = strings.ReplaceAll(s, "_", "")
	i := 0
	digits := func() bool {
		from := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		return i > from
	}
	sign := func() {
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
	}
	sign()
	some := digits()
	if i < len(s) && s[i] == '.' {
		i++
		some = digits() || some
	}
	if !some {
		return 0
	}
	end := i
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		sign()
		if digits() {
			end = i
		}
	}
	f, _ := strconv.ParseFloat(s[:end], 64) // past the largest real it is infinite
	return f
}

// evalEnumMethod evaluates an enum method (LRM 6.19.5).
func (b *binder) evalEnumMethod(n *BCall, t *Enum) (Const, bool) {
	member := func(i int) (Const, bool) {
		if t.Members[i].Unknown {
			return b.noValue()
		}
		return b.conv(intConst(t.Members[i].Value), t), true
	}
	switch n.Method {
	case "num":
		return intConst(svint.FromInt64(32, int64(len(t.Members))).AsSigned()), true
	case "first", "last":
		if len(t.Members) == 0 {
			return b.notConst("6.19.5", n.src, "the enum has no members")
		}
		if n.Method == "first" {
			return member(0)
		}
		return member(len(t.Members) - 1)
	case "name", "next", "prev":
	default:
		return b.notConst("6.19.5", n.src, "a call of %q is not a constant expression", n.Method)
	}
	recv, ok := b.eval(n.Recv)
	if !ok {
		return Const{}, false
	}
	at := enumIndex(b, t, recv)
	if at < 0 && slices.ContainsFunc(t.Members, func(m EnumMember) bool { return m.Unknown }) {
		return b.noValue() // it may be that one
	}
	if n.Method == "name" {
		if at < 0 {
			return strConst(""), true
		}
		return strConst(ident.Bare(t.Members[at].Name)), true // LRM 5.6.1
	}
	if at < 0 {
		// Not a member: the default initial value of the type (LRM 6.19.5.3).
		d, _ := defaultValue(t.Base)
		return b.conv(d, t), true
	}
	step := int64(1)
	if len(n.Args) > 0 {
		c, ok := b.eval(n.Args[0])
		if !ok {
			return Const{}, false
		}
		v, known := b.conv(c, typeInt).Int.Int64()
		if !known {
			return b.notConst("6.19.5", n.src, "the count of %s is not a known integer", n.Method)
		}
		step = int64(uint32(v)) // N is an int unsigned (LRM 6.19.5.3)
	}
	count := int64(len(t.Members))
	if n.Method == "prev" {
		step = -step
	}
	return member(int(((int64(at)+step)%count + count) % count))
}

// enumIndex is the position of v among the members of t, or -1.
func enumIndex(b *binder, t *Enum, v Const) int {
	if v.Kind != ConstInt {
		return -1
	}
	x := b.conv(v, t.Base).Int
	for i, m := range t.Members {
		if !m.Unknown && svint.CaseEq(x, b.conv(intConst(m.Value), t.Base).Int).Bit(0) == svint.Bit1 {
			return i
		}
	}
	return -1
}

// setString runs a string method that changes a string held by a constant
// function (LRM 6.16.2, 6.16.11 to 6.16.15, 13.4.3).
func (it *interp) setString(sc *Scope, call *ast.Call) (Const, bool) {
	m := call.Func.(*ast.MemberSelect)
	l, ok := it.lvalue(sc, m.X)
	if !ok {
		return Const{}, false
	}
	want := 1
	if m.Member == "putc" {
		want = 2
	}
	if len(call.Args) != want {
		return Const{}, it.fail("6.16", call, "wrong number of arguments to %s", m.Member)
	}
	args := make([]Const, len(call.Args))
	for i, a := range call.Args {
		if args[i], ok = it.evalIn(sc, a, nil); !ok {
			return Const{}, false
		}
	}
	if l.skip {
		return Const{}, true
	}
	b := it.b
	return Const{}, it.update(call, l, func(cur Const) (Const, bool) {
		s := b.conv(cur, String).Str
		if m.Member == "putc" {
			i, ok1 := b.conv(args[0], typeInt).Int.Int64()
			c, ok2 := b.conv(args[1], NewIntegral(BaseByte)).Int.Int64()
			if !ok1 || !ok2 {
				return Const{}, it.fail("6.16", call, "the arguments of putc are not known integers")
			}
			if i < 0 || i >= int64(len(s)) || c == 0 {
				return strConst(s), true // LRM 6.16.2: the string is unchanged
			}
			b.madeText(len(s))
			bs := []byte(s)
			bs[i] = byte(c)
			return strConst(string(bs)), true
		}
		if m.Member == "realtoa" {
			r := b.conv(args[0], typeReal)
			if r.Kind != ConstReal {
				return Const{}, it.fail("6.16", call, "the argument of realtoa is not a known real")
			}
			return strConst(strconv.FormatFloat(r.Real, 'g', -1, 64)), true
		}
		v := b.conv(args[0], NewIntegral(BaseInteger)).Int
		var out string
		switch m.Member {
		case "itoa":
			out = v.Decimal()
		case "hextoa":
			out = trimZeros(v.Hex())
		case "octtoa":
			out = trimZeros(v.Octal())
		case "bintoa":
			out = trimZeros(v.Binary())
		}
		return strConst(out), true
	})
}

// trimZeros drops the leading zeros of a digit string, keeping one digit.
func trimZeros(s string) string {
	t := strings.TrimLeft(s, "0")
	if t == "" {
		return "0"
	}
	return t
}
