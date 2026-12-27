package elab

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/diag"
)

// castExpr is an expression whose value TestCastOperandWidth works out itself,
// from the LRM and without the code under test. Its self-determined type has
// width bits (LRM 11.6.1) and is signed if signed is set (LRM 11.8.1), and in
// gives its bits when the expression is worked out in w bits, extending its
// operands with their sign if s is set (LRM 11.8.2).
type castExpr struct {
	text   string
	width  int
	signed bool
	in     func(w int, s bool) *big.Int
}

func lowBits(v *big.Int, w int) *big.Int {
	return new(big.Int).And(v, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(w)), big.NewInt(1)))
}

// asNumber reads v, w bits, as a number.
func asNumber(v *big.Int, w int, signed bool) *big.Int {
	if signed && v.Bit(w-1) == 1 {
		return new(big.Int).Sub(v, new(big.Int).Lsh(big.NewInt(1), uint(w)))
	}
	return v
}

// castLeaf is an operand that has the value v whatever is around it.
func castLeaf(text string, width int, signed bool, v *big.Int) castExpr {
	v = lowBits(v, width)
	return castExpr{text, width, signed, func(w int, s bool) *big.Int { return lowBits(asNumber(v, width, s), w) }}
}

// alone is e worked out in its own bits.
func (e castExpr) alone() *big.Int { return e.in(e.width, e.signed) }

func castUnary(op string, x castExpr) castExpr {
	return castExpr{op + "(" + x.text + ")", x.width, x.signed, func(w int, s bool) *big.Int {
		v := x.in(w, s)
		if op == "~" {
			return lowBits(new(big.Int).Not(v), w)
		}
		return lowBits(new(big.Int).Neg(v), w)
	}}
}

// castBinary is an operator whose operands both take the width around it.
func castBinary(op string, x, y castExpr) castExpr {
	return castExpr{"(" + x.text + " " + op + " " + y.text + ")", max(x.width, y.width), x.signed && y.signed, func(w int, s bool) *big.Int {
		a, b, r := asNumber(x.in(w, s), w, s), asNumber(y.in(w, s), w, s), new(big.Int)
		switch op {
		case "+":
			r.Add(a, b)
		case "-":
			r.Sub(a, b)
		case "*":
			r.Mul(a, b)
		case "/":
			r.Quo(a, b)
		case "%":
			r.Rem(a, b)
		case "|":
			r.Or(a, b)
		case "^":
			r.Xor(a, b)
		}
		return lowBits(r, w)
	}}
}

// castShift is an operator whose right operand is worked out on its own.
func castShift(op string, x, y castExpr) castExpr {
	return castExpr{"(" + x.text + " " + op + " " + y.text + ")", x.width, x.signed, func(w int, s bool) *big.Int {
		v, r := x.in(w, s), new(big.Int)
		n := uint(y.alone().Uint64())
		switch op {
		case "<<":
			r.Lsh(v, n)
		case ">>":
			r.Rsh(v, n)
		case ">>>":
			r.Rsh(asNumber(v, w, s), n)
		case "**":
			r.Exp(asNumber(v, w, s), big.NewInt(int64(n)), nil)
		}
		return lowBits(r, w)
	}}
}

// castTo is e assigned to a variable of the given width: worked out in the
// wider of the two, by its own signedness, and cut (LRM 6.24.1, 10.7).
func castTo(text string, width int, signed bool, e castExpr) castExpr {
	return castLeaf(text+"'("+e.text+")", width, signed, e.in(max(width, e.width), e.signed))
}

// castOperands are operands of casts made from a and b. In the first ones the
// width of the cast reaches a and b, and in the others something stops it.
func castOperands(a, b castExpr) []castExpr {
	num := func(n int64) castExpr { return castLeaf(fmt.Sprintf("3'd%d", n), 3, false, big.NewInt(n)) }
	snum := func(n int64) castExpr { return castLeaf(fmt.Sprintf("4'sd%d", n), 4, true, big.NewInt(n)) }
	sum := castBinary("+", a, b)
	same := castLeaf("", 1, false, big.NewInt(0))
	if a.width == b.width && a.alone().Cmp(b.alone()) == 0 {
		same = castLeaf("", 1, false, big.NewInt(1))
	}
	bit := func(text string, set bool) castExpr {
		if set {
			return castLeaf(text, 1, false, big.NewInt(1))
		}
		return castLeaf(text, 1, false, big.NewInt(0))
	}
	own := sum.alone()
	list := []castExpr{
		sum, castBinary("-", a, b), castBinary("*", a, b), castBinary("^", a, castUnary("~", b)),
		castBinary("/", sum, snum(3)), castBinary("%", sum, snum(5)), castBinary("/", sum, num(3)),
		castShift("<<", a, num(3)), castShift(">>", sum, num(1)), castShift(">>>", sum, num(1)), castShift("**", a, num(2)),
		castUnary("~", a), castUnary("-", a), castUnary("-", sum), castShift(">>", castUnary("~", a), num(2)),
		castTo("16", 16, sum.signed, sum), castBinary("+", castTo("5", 5, sum.signed, sum), a),
		{"(1'b1 ? " + sum.text + " : " + b.text + ")", sum.width, sum.signed, sum.in},
		// Controls: each of these is worked out in its own bits (LRM 11.6.1).
		a,
		castLeaf("{"+sum.text+"}", sum.width, false, own),
		castLeaf("{2{"+sum.text+"}}", 2*sum.width, false, new(big.Int).Add(own, new(big.Int).Lsh(own, uint(sum.width)))),
		castShift("<<", num(1), castBinary("+", castLeaf("2'd3", 2, false, big.NewInt(3)), castLeaf("2'd2", 2, false, big.NewInt(2)))),
		bit("("+sum.text+" == "+castUnary("-", castUnary("-", sum)).text+")", true),
		bit("(|"+sum.text+")", own.Sign() != 0),
		bit("(&"+sum.text+")", own.Cmp(lowBits(big.NewInt(-1), sum.width)) == 0),
		castLeaf("signed'("+sum.text+")", sum.width, true, own),
		castLeaf("unsigned'("+sum.text+")", sum.width, false, own),
		castLeaf("$signed("+sum.text+")", sum.width, true, own),
		castLeaf("twice("+sum.text+")", 12, false, new(big.Int).Lsh(lowBits(asNumber(sum.in(max(6, sum.width), sum.signed), max(6, sum.width), false), 6), 1)),
		castLeaf("TAB[3'(2'd3 + 2'd2)]", 8, false, big.NewInt(1<<5)),
	}
	if same.alone().Sign() != 0 {
		list = append(list, bit("("+a.text+" == "+b.text+")", true))
	}
	return list
}

// castTable is modules that check the value and width of every cast form of
// every operand of castOperands, in each place a constant is worked out, against
// the model above.
func castTable() (src string, cases int) {
	type target struct {
		text   string
		width  int
		signed *bool // nil for a size, which keeps the operand's
	}
	yes, no := true, false
	targets := []target{
		{"3", 3, nil}, {"N16", 16, nil}, {"(N16+1)", 17, nil}, {"40", 40, nil},
		{"byte", 8, &yes}, {"int", 32, &yes}, {"longint", 64, &yes}, {"u16", 16, &no}, {"s16", 16, &yes}, {"u5", 5, &no},
		{"pair", 20, &no}, {"en", 12, &no}, {"T", 24, &yes}, {"p::u33", 33, &no},
	}
	var sb strings.Builder
	sb.WriteString("package p; typedef logic [32:0] u33; endpackage\n")
	for _, w := range [][2]int{{4, 4}, {4, 6}, {7, 5}} {
		for signs := range 4 {
			for vals := range 3 {
				leaf := func(w int, signed bool, v *big.Int) castExpr {
					s := ""
					if signed {
						s = "s"
					}
					v = lowBits(v, w)
					return castLeaf(fmt.Sprintf("%d'%sd%s", w, s, v), w, signed, v)
				}
				ones := func(w int) *big.Int { return big.NewInt(1<<w - 1) }
				va, vb := ones(w[0]), big.NewInt(1)
				switch vals {
				case 1:
					va, vb = ones(w[0]-1), ones(w[1]-1) // the greatest, if signed
				case 2:
					va, vb = big.NewInt(1<<(w[0]-1)), ones(w[1]) // the least, and -1
				}
				a, b := leaf(w[0], signs&1 != 0, va), leaf(w[1], signs&2 != 0, vb)
				fmt.Fprintf(&sb, `module m%d_%d_%d_%d #(parameter type T = logic signed [23:0]) ();
  localparam int N16 = 16;
  typedef logic [15:0] u16; typedef logic signed [15:0] s16; typedef logic [4:0] u5;
  typedef struct packed {logic [11:0] hi; logic signed [7:0] lo;} pair;
  typedef enum logic [11:0] {E0, E1} en;
  localparam logic [7:0][7:0] TAB = {8'h80, 8'h40, 8'h20, 8'h10, 8'h08, 8'h04, 8'h02, 8'h01};
  function automatic logic [11:0] twice(logic [5:0] x); return 12'(x) << 1; endfunction
`, w[0], w[1], signs, vals)
				id := 0
				for i, e := range castOperands(a, b) {
					for j, t := range targets {
						signed := e.signed
						if t.signed != nil {
							signed = *t.signed
						}
						c := castTo(t.text, t.width, signed, e)
						want := c.in(72, signed)
						id++
						cases++
						// Assigned to 72 bits, which do not reach the operand,
						// a cast is extended by its own sign.
						switch (i + j) % 4 {
						case 0:
							fmt.Fprintf(&sb, "  localparam logic [71:0] v%d = %s;\n", id, c.text)
						case 1:
							fmt.Fprintf(&sb, "  function automatic logic [71:0] f%d(int k); logic [71:0] r; r = %s; return r; endfunction\n  localparam logic [71:0] v%d = f%d(0);\n", id, c.text, id, id)
						case 2:
							fmt.Fprintf(&sb, "  wire [8'(%s) : 0] d%d; localparam logic [71:0] v%d = %s;\n", c.text, id, id, c.text)
							fmt.Fprintf(&sb, "  if ($bits(d%d) != %d) $error(\"dimension %d\");\n", id, dimension(want, signed), id)
						case 3:
							fmt.Fprintf(&sb, "  case (%s) %d'%sh%x: begin localparam int hit = 1; end default: $error(\"case %d\"); endcase\n", c.text, c.width, map[bool]string{true: "s"}[signed], c.alone(), id)
							fmt.Fprintf(&sb, "  localparam logic [71:0] v%d = %s;\n", id, c.text)
						}
						fmt.Fprintf(&sb, "  if (v%d !== 72'h%x || $bits(%s) != %d) $error(\"value %d\");\n", id, want, c.text, t.width, id)
					}
				}
				sb.WriteString("endmodule\n")
			}
		}
	}
	return sb.String(), cases
}

// dimension is the bits of "[8'(v) : 0]", whose left bound may be negative.
func dimension(v *big.Int, signed bool) int64 {
	n := asNumber(lowBits(v, 8), 8, signed).Int64()
	if n < 0 {
		n = -n
	}
	return n + 1
}

// The operand of a cast is worked out as the right side of an assignment to the
// casting type is (LRM 6.24.1, 10.7, 11.6.1, 11.8.2).
func TestCastOperandWidth(t *testing.T) {
	src, cases := castTable()
	if cases < 10000 {
		t.Fatalf("only %d cases", cases)
	}
	_, ds := elaborate(t, src, Options{})
	lines := strings.Split(src, "\n")
	for i, d := range ds {
		if i == 20 {
			t.Fatalf("and %d more", len(ds)-i)
		}
		t.Errorf("%s: %s", d.Message, lines[d.Range.Line])
	}
}

// A cast inside a cast is bound once, however deep.
func TestNestedCastsAreBoundOnce(t *testing.T) {
	x, want := "4'd15", big.NewInt(15)
	for i := range 60 {
		x = fmt.Sprintf("%d'(%s + 4'd15)", 5+i, x)
		want = lowBits(want.Add(want, big.NewInt(15)), 5+i)
	}
	start := time.Now()
	d := mustElab(t, "module m; localparam longint V = "+x+"; endmodule", Options{})
	if got := paramStr(d.Tops[0], "V"); got != fmt.Sprintf("64'sh%016x", want) {
		t.Errorf("V is %s, want %x", got, want)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("took %v", took)
	}
}

// Where the type or the size of a cast is not known, its value is not either:
// what the operand gives in its own bits is no answer (LRM 6.24.1).
func TestCastToWhatIsNotKnown(t *testing.T) {
	for _, src := range []string{
		// Class and module parameters without a value, or whose type is not known.
		"class G #(type T); function int f(); int a[T'(4'hf + 4'h1)]; return a[3]; endfunction endclass module m; G #(int) g; endmodule",
		"class G #(type T); typedef struct packed {T a; logic b;} s; function void f(); typedef enum logic [5:0] {A = s'(4'hf + 4'h1), B = 0} e; e x; endfunction endclass module m; G #(int) g; endmodule",
		"class G #(int N); typedef enum logic [5:0] {A = N'(4'hf + 4'h1), B = 0} e; e x; endclass module m; G #(9) g; endmodule",
		"module m; endmodule module u #(parameter type T) (); if (T'(4'hf + 4'h1) == 0) $error(\"x\"); endmodule",
		"module m; endmodule module u #(parameter type T) (); function automatic int f(); return T'(4'hf + 4'h1); endfunction localparam int F = f(); if (F == 0) $error(\"x\"); endmodule",
	} {
		c := compile(t, map[string]string{"t.sv": src})
		_, ds := Elaborate(context.Background(), c, Options{})
		if ds = append(ds, c.Model().CheckStatements()...); len(ds) != 0 {
			t.Errorf("%s: %v", src, ds)
		}
	}
}

// A size past any type svparse has is a limit where the operand is worked out
// in that many bits, and no guess; an operand of its own width fits.
func TestCastToAnOverwideSize(t *testing.T) {
	for _, x := range []string{"8'hff + 8'h1", "~4'h0 / 4'd7", "1'b1 ? 4'hf + 4'h1 : 4'h0", "'1"} {
		_, ds := elaborate(t, "module m; localparam int P = 100000000'("+x+"); endmodule", Options{})
		if len(ds) != 1 || ds[0].Code != diag.CodeConstantLimit {
			t.Errorf("%s: want one limit, got %v", x, ds)
		}
	}
	d := mustElab(t, "module m; localparam int P = 100000000'(1'b1 ? 8'd7 & 8'd15 : 8'd0), Q = 1000000'(8'hff + 8'h1); wire [7:0] a, b; wire [15:0] w = 100000000'(a + b); endmodule", Options{})
	if p, q := paramStr(d.Tops[0], "P"), paramStr(d.Tops[0], "Q"); p != "32'sh00000007" || q != "32'sh00000100" {
		t.Errorf("P is %s and Q %s", p, q)
	}
}

// What is wrong with the operand of a cast is reported once.
func TestCastOperandReportedOnce(t *testing.T) {
	for _, c := range []struct{ src, code string }{
		{"localparam int P = 16'(8'hff + nope);", diag.CodeUndeclared},
		{"localparam int P = 16'(12'(8'hff + nope) + 1);", diag.CodeUndeclared},
		{"int v; localparam int P = 16'(8'hff + v);", diag.CodeNotConstant},
		{"chandle c; localparam int P = int'(c);", diag.CodeIncompatibleTypes},
	} {
		_, ds := elaborate(t, "module m; "+c.src+" endmodule", Options{})
		n := 0
		for _, d := range ds {
			if d.Code == c.code {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s: want one %s, got %v", c.src, c.code, ds)
		}
	}
}
