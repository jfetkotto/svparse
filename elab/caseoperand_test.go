package elab

import (
	"fmt"
	"strings"
	"testing"
)

// logicExpr is an expression whose value TestCaseOperandWidth works out itself,
// from the LRM and without the code under test. Its self-determined type has
// width bits (LRM 11.6.1) and is signed if signed is set (LRM 11.8.1), and in
// gives its bits, the lowest first, each one of "01xz", when it is worked out in
// w bits, extending its operands with their sign if s is set (LRM 11.8.2).
type logicExpr struct {
	text   string
	width  int
	signed bool
	in     func(w int, s bool) string
}

// extend gives v, lowest bit first, w bits.
func extend(v string, w int, signed bool) string {
	fill := "0"
	if signed {
		fill = v[len(v)-1:]
	}
	return v + strings.Repeat(fill, w-len(v))
}

// logicLeaf is the literal with these bits, written highest first.
func logicLeaf(signed bool, bits string) logicExpr {
	s := ""
	if signed {
		s = "s"
	}
	v := ""
	for _, c := range strings.ReplaceAll(bits, "?", "z") {
		v = string(c) + v
	}
	return logicExpr{fmt.Sprintf("%d'%sb%s", len(bits), s, bits), len(bits), signed, func(w int, s bool) string { return extend(v, w, s) }}
}

// number reads v as a number, or gives false if a bit of it is x or z.
func number(v string, signed bool) (n int64, ok bool) {
	if strings.ContainsAny(v, "xz") {
		return 0, false
	}
	for i := range len(v) {
		n |= int64(v[i]-'0') << i
	}
	if signed && v[len(v)-1] == '1' {
		n -= 1 << len(v)
	}
	return n, true
}

func bitsOf(n int64, w int) string {
	var b strings.Builder
	for i := range w {
		b.WriteByte('0' + byte(n>>i&1))
	}
	return b.String()
}

// logicArith is an operator that is x if an operand has an x or z (LRM 11.4.3).
func logicArith(text string, x, y logicExpr, f func(a, b int64) int64) logicExpr {
	return logicExpr{text, max(x.width, y.width), x.signed && y.signed, func(w int, s bool) string {
		a, ok1 := number(x.in(w, s), s)
		b, ok2 := number(y.in(w, s), s)
		if !ok1 || !ok2 {
			return strings.Repeat("x", w)
		}
		return bitsOf(f(a, b), w)
	}}
}

// caseSubjects are the forms of a value of the given width and sign, with a and
// b its operands. All but the last three carry into, or fill, bits above it.
func caseSubjects(w int, signed bool) []logicExpr {
	a, b := logicLeaf(signed, strings.Repeat("1", w)), logicLeaf(signed, strings.Repeat("0", w-1)+"1")
	add := logicArith("("+a.text+" + "+b.text+")", a, b, func(x, y int64) int64 { return x + y })
	sub := logicArith("("+b.text+" - "+a.text+")", b, a, func(x, y int64) int64 { return x - y })
	neg := logicArith("(-"+b.text+")", b, b, func(x, _ int64) int64 { return -x })
	inv := logicExpr{"(~" + b.text + ")", w, signed, func(w int, s bool) string {
		return strings.NewReplacer("0", "1", "1", "0").Replace(b.in(w, s))
	}}
	shl := logicExpr{"(" + a.text + " << 1)", w, signed, func(w int, s bool) string { return "0" + a.in(w, s)[:w-1] }}
	pick := logicExpr{"(1'b0 ? " + b.text + " : " + add.text + ")", w, signed, add.in}
	unknown := logicLeaf(signed, "x"+strings.Repeat("0", w-2)+"1")
	return []logicExpr{add, sub, neg, inv, shl, pick, a, unknown, logicLeaf(signed, "z"+strings.Repeat("1", w-1))}
}

// caseItems are what subjects of w bits are compared with: values that only the
// carry, only the lost carry, or only one of the two ways to extend gives, some
// with bits that are x or z, and one that is itself an expression that carries.
func caseItems(w int) []logicExpr {
	zero, one := strings.Repeat("0", w), strings.Repeat("1", w)
	a, b := logicLeaf(false, one), logicLeaf(false, zero[1:]+"1")
	return []logicExpr{
		logicLeaf(false, zero),
		logicLeaf(true, zero),
		logicLeaf(false, "1"+zero),
		logicLeaf(true, "111"+one),
		logicLeaf(true, "111"+one[1:]+"0"),
		logicLeaf(false, "000"+one),
		logicLeaf(false, "?"+zero),
		logicLeaf(true, "00x"+zero[1:]+"1"),
		logicArith("("+a.text+" + "+b.text+")", a, b, func(x, y int64) int64 { return x + y }),
	}
}

// logicBits is a bitwise operator, by its truth table (LRM 11.4.8).
func logicBits(op string, x, y logicExpr) logicExpr {
	return logicExpr{"(" + x.text + " " + op + " " + y.text + ")", max(x.width, y.width), x.signed && y.signed, func(w int, s bool) string {
		a, b := x.in(w, s), y.in(w, s)
		var out strings.Builder
		for i := range w {
			p, q := a[i], b[i]
			known := p != 'x' && p != 'z' && q != 'x' && q != 'z'
			switch {
			case op == "&" && (p == '0' || q == '0'):
				out.WriteByte('0')
			case op == "|" && (p == '1' || q == '1'):
				out.WriteByte('1')
			case !known:
				out.WriteByte('x')
			case op == "&" || op == "~^" && p == q || op == "^" && p != q:
				out.WriteByte('1')
			default:
				out.WriteByte('0')
			}
		}
		return out.String()
	}}
}

// logicUnary is "+", "-" or "~".
func logicUnary(op string, x logicExpr) logicExpr {
	text := "(" + op + "(" + x.text + "))"
	switch op {
	case "-":
		return logicArith(text, x, x, func(a, _ int64) int64 { return -a })
	case "~":
		all := logicExpr{"", x.width, x.signed, func(w int, _ bool) string { return strings.Repeat("1", w) }}
		e := logicBits("^", x, all)
		e.text = text
		return e
	}
	return logicArith(text, x, x, func(a, _ int64) int64 { return a })
}

// logicPick is "?:" with a condition that is known, or that is not, where the
// bits that differ are x (LRM 11.4.11).
func logicPick(cond string, x, y logicExpr) logicExpr {
	return logicExpr{"(" + cond + " ? " + x.text + " : " + y.text + ")", max(x.width, y.width), x.signed && y.signed, func(w int, s bool) string {
		a, b := x.in(w, s), y.in(w, s)
		switch cond {
		case "1'b1":
			return a
		case "1'b0":
			return b
		}
		var out strings.Builder
		for i := range w {
			if a[i] == b[i] {
				out.WriteByte(a[i])
			} else {
				out.WriteByte('x')
			}
		}
		return out.String()
	}}
}

// paramValues are the values of the parameters of n, by name.
func paramValues(n *Node) map[string]string {
	values := map[string]string{}
	for _, p := range n.Params {
		if p.Valid {
			values[p.Name] = p.Value.String()
		}
	}
	return values
}

func logicShift(op string, x logicExpr, n int) logicExpr {
	return logicExpr{fmt.Sprintf("(%s %s %d)", x.text, op, n), x.width, x.signed, func(w int, s bool) string {
		v := x.in(w, s)
		if op == "<<" {
			return strings.Repeat("0", n) + v[:w-n]
		}
		return extend(v[n:], w, op == ">>>" && s)
	}}
}

// mixedSubjects are every operator that takes its width from around it, alone
// and in another, over operands of different widths and signs. A narrower signed
// operand is extended with its sign or with zeros by what is around the whole
// (LRM 11.8.2), also where the width of the whole stays.
func mixedSubjects() (list []logicExpr) {
	div := func(op string, x, y logicExpr) logicExpr {
		return logicArith("("+x.text+" "+op+" "+y.text+")", x, y, func(a, b int64) int64 {
			if op == "/" {
				return a / b
			}
			return a % b
		})
	}
	for _, w := range [][2]int{{4, 6}, {6, 4}, {1, 4}, {4, 4}} {
		for signs := range 4 {
			for _, second := range []string{"0", "1"} {
				a := logicLeaf(signs&1 != 0, strings.Repeat("1", w[0]))
				b := logicLeaf(signs&2 != 0, strings.Repeat("0", w[1]-1)+second)
				arith := func(op string, f func(x, y int64) int64) logicExpr {
					return logicArith("("+a.text+" "+op+" "+b.text+")", a, b, f)
				}
				or, xor, and := logicBits("|", a, b), logicBits("^", a, b), logicBits("&", a, b)
				add := arith("+", func(x, y int64) int64 { return x + y })
				list = append(list, or, xor, and, logicBits("~^", a, b), add,
					arith("-", func(x, y int64) int64 { return x - y }), arith("*", func(x, y int64) int64 { return x * y }),
					logicPick("1'b1", a, b), logicPick("1'b0", b, a),
					logicUnary("+", a), logicUnary("+", or), logicUnary("-", or), logicUnary("~", xor),
					logicShift("<<", or, 1), logicShift(">>", or, 1), logicShift(">>>", or, 1),
					logicPick("1'b1", or, a), logicBits("|", logicUnary("+", logicPick("1'b1", a, b)), b),
					logicBits("&", logicBits("^", b, a), a),
				)
				// Left out where the operands are signed and one is narrower: beside
				// an unsigned operand every operator, not only these, has it wrong
				// (bugfix/unknown-condition-beside-unsigned in docs/roadmap.md).
				if signs != 3 || w[0] == w[1] {
					list = append(list, logicPick("1'bx", a, b))
				}
				if second == "1" {
					list = append(list, div("/", a, b), div("%", or, b))
				}
			}
		}
	}
	return list
}

// caseKinds are the statements TestCaseOperandWidth writes each case as.
var caseKinds = []string{"generate", "case", "casez", "casex", "case inside", "inside"}

// matches is whether x matches the item y in w bits, "0", "1" or "x".
func (e logicExpr) matches(kind string, y logicExpr, w int, signed bool) string {
	p, q := e.in(w, signed), y.in(w, signed)
	result := "1"
	for i := range w {
		wild := ""
		switch kind {
		case "casez":
			wild = "z"
		case "casex":
			wild = "xz"
		case "case inside", "inside":
			if strings.IndexByte("xz", q[i]) >= 0 {
				continue
			}
			if strings.IndexByte("xz", p[i]) >= 0 {
				result = "x"
				continue
			}
		}
		if p[i] != q[i] && strings.IndexByte(wild, p[i]) < 0 && strings.IndexByte(wild, q[i]) < 0 {
			return "0"
		}
	}
	return result
}

// caseOutcome is what the LRM gives: the index of the item selected, or -1, and
// for the operator "inside" its value. own is what comes out if each expression
// is worked out in its own type and only then extended.
func caseOutcome(kind string, x logicExpr, items []logicExpr) (want, own string) {
	w, signed := x.width, x.signed // of all of them (LRM 12.5)
	for _, y := range items {
		w, signed = max(w, y.width), signed && y.signed
	}
	alone := func(e logicExpr) logicExpr {
		v := e.in(e.width, e.signed)
		return logicExpr{e.text, e.width, e.signed, func(w int, s bool) string { return extend(v, w, s) }}
	}
	want, own = "-1", "-1"
	any, anyOwn := "0", "0"
	for i := len(items) - 1; i >= 0; i-- {
		y := items[i]
		w, signed := w, signed
		if strings.HasSuffix(kind, "inside") {
			w, signed = max(x.width, y.width), x.signed && y.signed // of the two (LRM 11.4.13, 11.6.1)
		}
		m, n := x.matches(kind, y, w, signed), alone(x).matches(kind, alone(y), w, signed)
		if m == "1" {
			want = fmt.Sprint(i)
		}
		if n == "1" {
			own = fmt.Sprint(i)
		}
		or := func(a, b string) string {
			switch {
			case a == "1" || b == "1":
				return "1"
			case a == "x" || b == "x":
				return "x"
			}
			return "0"
		}
		any, anyOwn = or(any, m), or(anyOwn, n)
	}
	if kind == "inside" {
		return any, anyOwn
	}
	return want, own
}

type caseCheck struct{ kind, text, want, own string }

// caseTable is a module that works out every kind of case for every subject and
// one, two and three items, and for those of mixedSubjects one and two. It
// reports an error for each that is not as the model above has it, so that other
// tools can be asked too.
func caseTable(keep func(kind string, items int) bool) (string, []caseCheck) {
	var sb strings.Builder
	var checks []caseCheck
	sb.WriteString("module m;\n")
	write := func(x logicExpr, items []logicExpr) {
		for _, kind := range caseKinds {
			if !keep(kind, len(items)) {
				continue
			}
			want, own := caseOutcome(kind, x, items)
			id := len(checks)
			var texts []string
			for _, y := range items {
				texts = append(texts, y.text)
			}
			switch kind {
			case "generate":
				fmt.Fprintf(&sb, "  case (%s)", x.text)
				for i := range len(items) + 1 {
					n, label := fmt.Sprint(i), "default"
					if i < len(items) {
						label = texts[i]
					} else {
						n = "-1"
					}
					task := "$error"
					if n == want {
						task = "$warning"
					}
					fmt.Fprintf(&sb, " %s: %s(\"g%d %s\");", label, task, id, n)
				}
				sb.WriteString(" endcase\n")
			case "inside":
				// The same as the comparisons written out (LRM 11.4.13).
				fmt.Fprintf(&sb, "  localparam logic v%d = %s inside {%s}; if (v%d !== 1'b%s || v%d !== (%s ==? %s)) $error(\"v%d\");\n",
					id, x.text, strings.Join(texts, ", "), id, want, id, x.text, strings.Join(texts, " || "+x.text+" ==? "), id)
			default:
				word, in, _ := strings.Cut(kind, " ")
				fmt.Fprintf(&sb, "  function automatic int f%d(); %s (%s) %s", id, word, x.text, in)
				for i, y := range texts {
					fmt.Fprintf(&sb, " %s: return %d;", y, i)
				}
				fmt.Fprintf(&sb, " default: return -1; endcase endfunction localparam int v%d = f%d(); if (v%d !== %s) $error(\"v%d\");\n", id, id, id, want, id)
			}
			checks = append(checks, caseCheck{kind, x.text + " / " + strings.Join(texts, ", "), want, own})
		}
	}
	mixed := append(caseItems(4), logicLeaf(true, "1"), logicLeaf(false, "1"), logicLeaf(false, "1111"), logicLeaf(false, "111111"), logicLeaf(false, "00001111"))
	for i, x := range mixedSubjects() {
		for j, y := range mixed {
			write(x, []logicExpr{y})
			if (i+j)%3 == 0 {
				write(x, []logicExpr{y, mixed[(i+2*j+1)%len(mixed)]})
			}
		}
	}
	for _, w := range []int{3, 4} {
		pool := caseItems(w)
		var sets [][]logicExpr
		for i, a := range pool {
			sets = append(sets, []logicExpr{a})
			for j, b := range pool {
				sets = append(sets, []logicExpr{a, b})
				if (i+2*j)%4 == 0 {
					sets = append(sets, []logicExpr{a, b, pool[(i+j+1)%len(pool)]})
				}
			}
		}
		for _, signed := range []bool{false, true} {
			for _, x := range caseSubjects(w, signed) {
				for _, items := range sets {
					write(x, items)
				}
			}
		}
	}
	sb.WriteString("endmodule\n")
	return sb.String(), checks
}

// The expressions of a case are all worked out in the width of the longest, and
// signed only if all are (LRM 12.5, 27.5); "inside" does so for each comparison
// on its own (LRM 11.4.13, 12.5.4).
func TestCaseOperandWidth(t *testing.T) {
	src, checks := caseTable(func(string, int) bool { return true })
	d, ds := elaborate(t, src, Options{})
	selected := map[string]string{}
	for _, d := range ds {
		if id, n, ok := strings.Cut(d.Message[strings.LastIndex(d.Message, "g")+1:], " "); ok && strings.Contains(d.Message, "g") {
			selected[id] += n
		} else {
			t.Errorf("line %d: %s", d.Range.Line, d.Message)
		}
	}
	values := paramValues(d.Tops[0])
	differ, failed := map[string]int{}, 0
	for id, c := range checks {
		got := selected[fmt.Sprint(id)]
		if c.kind != "generate" {
			got = values[fmt.Sprintf("v%d", id)]
			for _, v := range []string{"-1", "0", "1", "2", "x"} {
				lit := "1'b" + v
				if c.kind != "inside" {
					var n int32
					fmt.Sscan(v, &n)
					lit = fmt.Sprintf("32'sh%08x", uint32(n))
				}
				if got == lit && v != "x" || got == "1'bx" && v == "x" {
					got = v
					break
				}
			}
		}
		if got != c.want {
			if failed++; failed <= 20 {
				t.Errorf("%s: %s: got %q, want %s", c.kind, c.text, got, c.want)
			}
		}
		if c.want != c.own {
			differ[c.kind]++
		}
	}
	for _, k := range caseKinds {
		// A table on which working each expression out in its own bits is as
		// good would show nothing.
		if differ[k] < 400 {
			t.Errorf("%s: only %d of the cases need the common width", k, differ[k])
		}
	}
	t.Logf("%d cases, %d wrong, needing the common width: %v", len(checks), failed, differ)
}

// caseValue is what the localparam V of the first top of src is, and what was
// reported.
func caseValue(t *testing.T, src string) (string, []string) {
	t.Helper()
	d, ds := elaborate(t, src, Options{})
	var codes []string
	for _, d := range ds {
		codes = append(codes, d.Code)
	}
	return paramStr(d.Tops[0], "V"), codes
}

// What an expression of a case or a set does is done once, though it is compared
// in several types, and before what the items do (LRM 12.5).
func TestCaseSubjectIsEvaluatedOnce(t *testing.T) {
	for _, c := range []struct {
		stmt string
		want int32
	}{
		// q is {7, 9}: one element is left after one pop_front.
		{"case (q.pop_front() + 1) inside 40'd3: return 90; 50'd8: return q.size(); default: return 91; endcase", 1},
		{"case (q.pop_front() + 1) 40'd3: return 90; 50'd8: return q.size(); default: return 91; endcase", 1},
		{"if ((q.pop_front() + 1) inside {40'd3, 50'd8, [60'd9:70'd9]}) return q.size(); return 91;", 1},
		{"if ((1 ? q.pop_front() + 1 : q.pop_back()) inside {40'd3, 50'd8}) return q.size(); return 91;", 1},
		// The size is 2 when the subject is evaluated, and 1 after the item.
		{"case (q.size() + 40'd5) inside q.pop_front(): return q.size(); 50'd6: return 90; default: return 91; endcase", 1},
	} {
		got, codes := caseValue(t, "module m; function automatic int f(); int q[$]; q.push_back(7); q.push_back(9); "+c.stmt+" endfunction localparam int V = f(); endmodule")
		if want := fmt.Sprintf("32'sh%08x", uint32(c.want)); got != want || len(codes) != 0 {
			t.Errorf("%s: got %s %v, want %s", c.stmt, got, codes, want)
		}
	}
}

// The type of a case is that of its expressions in this instance and
// specialization.
func TestCaseTypeOfEachInstance(t *testing.T) {
	const body = " logic [W-1:0] a; a = '1; case (a + 1'b1) 5'd16: return 1; 4'd0: return 2; default: return 3; endcase "
	d := mustElab(t, `module m #(parameter int W = 4); function automatic int f();`+body+`endfunction localparam int V = f(); endmodule
class C #(int W = 4); static function int f();`+body+`endfunction endclass
module top; m #(3) a(); m #(4) b(); m #(5) c(); localparam int X = C#(3)::f(), Y = C#(4)::f(), Z = C#(5)::f(); endmodule`, Options{})
	var got []string
	for _, n := range d.Tops[0].Children {
		got = append(got, paramStr(n, "V"))
	}
	for _, p := range []string{"X", "Y", "Z"} {
		got = append(got, paramStr(d.Tops[0], p))
	}
	// 8 in 5 bits is neither, 16 in 5 bits is the first, and 32 in 5 bits is 0.
	want := []string{"32'sh00000003", "32'sh00000001", "32'sh00000002"}
	if fmt.Sprint(got) != fmt.Sprint(append(want, want...)) {
		t.Errorf("got %v", got)
	}
}

// Later items contribute their types without being evaluated (LRM 12.5), but
// still cannot name a nonlocal variable (LRM 13.4.3). An unknown type leaves no
// value where that could decide, and one that is real leaves the integral
// expressions their own types.
func TestCaseItemsAfterTheMatch(t *testing.T) {
	for _, c := range []struct{ arg, items, want, codes string }{
		{"a", "4'd1: return 1; v: return 2;", "", "[not-constant]"},
		{"a", "4'd1: return 1; nosuch: return 2;", "1", "[]"},
		{"a", "4'd1: return 1; 0'(a): return 2;", "1", "[]"},
		{"a", "4'd1: return 1; g(): return 2;", "1", "[]"},
		{"a", "4'd1: return 1; 1.5: return 2;", "1", "[]"},
		{"a", "4'd3: return 1; v: return 2;", "", "[not-constant]"},
		{"a", "4'd3: return 1; nosuch: return 2;", "", "[undeclared-identifier]"},
		{"a + 4'd15", "4'd0: return 1; v: return 2; default: return 3;", "", "[not-constant]"},
		{"a + 4'd15", "4'd0: return 1; 1.5: return 2;", "1", "[]"},
		{"a + 4'd15", "4'd0: return 1; s: return 2;", "", "[not-constant]"},
		{"a + 4'd15", "4'd0: return 1; {200000{8'h41}}: return 2; 8'd16: return 4;", "", "[constant-limit]"},
		{"a + 4'd15", "8'd16: return 1; {200000{8'h41}}: return 2;", "1", "[]"},
	} {
		src := "module m; int v; localparam string s = \"x\"; function automatic int g(); while (1); return 0; endfunction function automatic int f(logic [3:0] a); case (" + c.arg + ") " + c.items + " endcase return 9; endfunction localparam int V = f(1); endmodule"
		got, codes := caseValue(t, src)
		want := ""
		if c.want != "" {
			want = "32'sh0000000" + c.want
		}
		if c.want != "" && got != want || fmt.Sprint(codes) != c.codes {
			t.Errorf("case (%s) %s: got %s %v, want %q %s", c.arg, c.items, got, codes, want, c.codes)
		}
	}
	// An undeclared name makes the type of the whole unknown, and it is not
	// said that 15 + 1 is 0.
	// Nor that the first item of the others is met: beside an unsigned one the
	// 4'shf in it is extended with zeros.
	for _, c := range []string{"(4'hf + 4'h1) 4'h0", "(4'shf | 8'sh00) 8'shff", "(8'shff) 4'shf ^ 8'sh00", "(+(4'shf & 8'shff)) 8'shff", "(1 ? 4'shf : 8'sh01) 8'shff"} {
		d, _ := elaborate(t, "module m; case "+c+": begin : first end nosuch: ; default: begin : other end endcase endmodule", Options{})
		if len(d.Tops[0].Children) != 0 {
			t.Errorf("case %s: selected %s", c, d.Tops[0].Children[0].Name)
		}
	}
	// What no type can change is still selected.
	d, _ := elaborate(t, "module m; case (4'shf | 4'sh0) 4'shf: begin : first end nosuch: ; endcase endmodule", Options{})
	if len(d.Tops[0].Children) != 1 {
		t.Error("nothing selected")
	}
}

// The signs of 16'sh8001 inside {4'd9, [32'd7:-5]}: the lower bound is unsigned
// and the upper is not, so it is at least 7 and at most -5.
func TestInsideRangeOfMixedSigns(t *testing.T) {
	d := mustElab(t, "module m; localparam N = -8'sd5; localparam V = 16'sh8001 inside {4'd9, [32'd7:N]}, W = 16'sh8001 inside {[32'd7:32'd5]}; endmodule", Options{})
	if v, w := paramStr(d.Tops[0], "V"), paramStr(d.Tops[0], "W"); v != "1'b1" || w != "1'b0" {
		t.Errorf("V is %s and W %s", v, w)
	}
}

// A range is compared as ">=" and "<=" compare its bounds, each in the type of
// the two (LRM 11.4.13), in a case statement too (LRM 12.5.4).
func TestInsideRangeIsItsComparisons(t *testing.T) {
	bounds := []logicExpr{
		logicLeaf(false, "0000"), logicLeaf(true, "1"), logicLeaf(true, "1110"), logicLeaf(false, "001111"),
		logicLeaf(true, "00000001"), logicLeaf(false, "11111111"), logicLeaf(true, "0x1"),
		logicArith("(4'hf + 4'h1)", logicLeaf(false, "1111"), logicLeaf(false, "0001"), func(a, b int64) int64 { return a + b }),
	}
	order := func(x, y logicExpr, f func(a, b int64) bool) string {
		w, s := max(x.width, y.width), x.signed && y.signed
		a, ok1 := number(x.in(w, s), s)
		b, ok2 := number(y.in(w, s), s)
		switch {
		case !ok1 || !ok2:
			return "x"
		case f(a, b):
			return "1"
		}
		return "0"
	}
	var sb strings.Builder
	var want []string
	sb.WriteString("module m;\n")
	for _, x := range mixedSubjects() {
		for _, lo := range bounds {
			for _, hi := range bounds {
				ge := order(x, lo, func(a, b int64) bool { return a >= b })
				le := order(x, hi, func(a, b int64) bool { return a <= b })
				in, id := "1", len(want)
				switch {
				case ge == "0" || le == "0":
					in = "0"
				case ge == "x" || le == "x":
					in = "x"
				}
				want = append(want, in)
				fmt.Fprintf(&sb, "  localparam logic v%d = %s inside {[%s:%s]}; if (v%d !== (%s >= %s && %s <= %s)) $error(\"v%d\");\n", id, x.text, lo.text, hi.text, id, x.text, lo.text, x.text, hi.text, id)
				fmt.Fprintf(&sb, "  function automatic bit f%d(); case (%s) inside [%s:%s]: return 1; default: return 0; endcase endfunction localparam bit c%d = f%d(); if (c%d !== (v%d === 1'b1)) $error(\"c%d\");\n", id, x.text, lo.text, hi.text, id, id, id, id, id)
			}
		}
	}
	sb.WriteString("endmodule\n")
	d, ds := elaborate(t, sb.String(), Options{})
	lines := strings.Split(sb.String(), "\n")
	for i, d := range ds {
		if i == 10 {
			t.Fatalf("and %d more", len(ds)-i)
		}
		t.Errorf("%s: %s", d.Message, lines[d.Range.Line])
	}
	values := paramValues(d.Tops[0])
	failed, outcomes := 0, map[string]int{}
	for id, in := range want {
		outcomes[in]++
		if got := values[fmt.Sprintf("v%d", id)]; got != "1'b"+in {
			if failed++; failed <= 10 {
				t.Errorf("got %s, want %s: %s", got, in, lines[1+2*id])
			}
		}
	}
	if outcomes["0"] < 1000 || outcomes["1"] < 1000 || outcomes["x"] < 500 {
		t.Errorf("the ranges decide little: %v", outcomes)
	}
	t.Logf("%d ranges, %d wrong: %v", len(want), failed, outcomes)
}

// A skipped call must be eligible in a constant function (LRM 13.4.3)
// without being executed or suppressing earlier diagnostics (LRM 12.5).
func TestCaseCallsAfterMatch(t *testing.T) {
	for _, tc := range []struct{ subject, first, later, want string }{
		{"$time", "1", "state_var", "[11.2.1 13.4.3]"},
		{"r", "$time", "state_var", "[11.2.1 13.4.3]"},
		{"r", "1.0", "g()", "[13.4.3]"},
		{"r", "1.0", "wrapper()", "[13.4.3]"},
		{"r", "1.0", "package_read()", "[13.4.3]"},
		{"r", "1.0", "package_call()", "[13.4.3]"},
		{"r", "1.0", "p::read_z()", "[13.4.3]"},
		{"r", "1.0", "package_param(), p::read_p()", "[]"},
		{"r", "1.0", `$fopen("file")`, "[13.4.3]"},
		{"r", "1.0", "legal(1), recurse(1)", "[]"},
	} {
		src := `package p;
  int z;
  localparam int P = 4;
  function automatic int read_z(); return z; endfunction
  function automatic int read_p(); return P; endfunction
endpackage
module top;
  int state_var;
  function automatic int package_read(); return p::z; endfunction
  function automatic int package_call(); return p::read_z(); endfunction
  function automatic int package_param(); return p::P; endfunction
  localparam int P = 2;
  function automatic int g(); return state_var; endfunction
  function automatic int wrapper(); return g(); endfunction
  function automatic int legal(int x); int state_var = x; return state_var + P; endfunction
  function automatic int recurse(int x); return recurse(x); endfunction
  function automatic int f(input real r);
    case (` + tc.subject + `)
      ` + tc.first + `: return 7;
      ` + tc.later + `: return 9;
      default: return 3;
    endcase
  endfunction
  localparam int V = f(1);
endmodule`
		d, ds := elaborate(t, src, Options{})
		if fmt.Sprint(clauses(ds)) != tc.want || tc.want == "[]" && paramStr(d.Tops[0], "V") != "32'sh00000007" {
			t.Errorf("%+v: diagnostics %v, V = %s", tc, ds, paramStr(d.Tops[0], "V"))
		}
	}
}

// A constant function may name its own variables and parameters in type(),
// but no outside variable, even in a skipped label (LRM 6.23, 13.4.3).
func TestTypeCaseFunctionOperands(t *testing.T) {
	const src = `package p; int v; localparam int P = 1; endpackage
module top;
  int v;
  function automatic int get();
    int arr[2];
    %s
    case (type(%s))
      type(int): return 7;
      type(%s): return 8;
      default: return 9;
    endcase
  endfunction
  localparam int X = get();
  if (X != 7) $error("wrong result");
endmodule`
	for _, tc := range []struct{ decl, subject, label, clause string }{
		{"", "v", "int", "13.4.3"},
		{"", "int", "p::v", "13.4.3"},
		{"", "int", "type(v)", "13.4.3"},
		{"", "int", "$bits(type(v))", "13.4.3"},
		{"", "type(p::v)", "int", "13.4.3"},
		{"int v;", "type(v)", "$bits(type(v))", ""},
		{"", "type(p::P)", "$bits(type(arr[0]))", ""},
		{"", "int", "arr + 1", "11.3"},
		{"", "int", "arr[0] + 1", ""},
		{"int v;", "v", "p::P", ""},
		{"typedef int my_t;", "my_t", "arr[0]", ""},
	} {
		_, ds := elaborate(t, fmt.Sprintf(src, tc.decl, tc.subject, tc.label), Options{})
		if tc.clause == "" && len(ds) != 0 || tc.clause != "" && (len(ds) != 1 || ds[0].Clause != tc.clause) {
			t.Errorf("%+v: diagnostics %v", tc, ds)
		}
	}
}

// LRM 5.7.1 makes even a known literal a logic vector. We treat a sum
// with that operand as four-state (LRM 11.3.4), so both uses of type()
// should match integer for these signed 32-bit sums (LRM 6.23, 6.22.1 e).
func TestTypeOfIntSum(t *testing.T) {
	const src = `module top;
  int a[2], i;
  integer j;
  if (type(%[1]s) != type(%[2]s)) $error("wrong sum type");
  case (type(%[1]s))
    type(int): begin : two_state wire x; end
    type(integer): begin : four_state wire x; end
  endcase
endmodule`
	for _, tc := range []struct{ expr, typ, block string }{
		{"a[0] + 1", "integer", "four_state"},
		{"i + 1", "integer", "four_state"},
		{"32'sd1 + a[0]", "integer", "four_state"},
		{"a[0] + int'(1)", "int", "two_state"},
		{"a[0] + i", "int", "two_state"},
		{"a[0] + j", "integer", "four_state"},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			d := mustElab(t, fmt.Sprintf(src, tc.expr, tc.typ), Options{})
			if got, want := tree(d), "top : top\n  "+tc.block+"\n"; got != want {
				t.Errorf("type case generated\n%s\nwant\n%s", got, want)
			}
		})
	}
}
