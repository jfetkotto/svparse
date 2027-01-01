package sema

import (
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/svint"
)

func parseExprText(t *testing.T, src string) ast.Expr {
	t.Helper()
	toks, _ := preprocessor.Preprocess("e.sv", src, nil)
	e, errs := parser.ParseExpr(toks)
	if len(errs) != 0 {
		t.Fatalf("parsing %q: %+v", src, errs)
	}
	return e
}

// ctxScope returns the scope of module "top" in src, or the unit scope if src
// is empty.
func ctxScope(t *testing.T, src string) (*Model, *Scope) {
	t.Helper()
	m, c := model(t, src+"\nmodule top; endmodule")
	return m, defScope(t, m, c, "top")
}

func evalStr(t *testing.T, m *Model, s *Scope, expr string, env *Env) (Const, []diag.Diagnostic) {
	t.Helper()
	return m.Eval(s, parseExprText(t, expr), env)
}

func mustEval(t *testing.T, m *Model, s *Scope, expr string) Const {
	t.Helper()
	c, ds := evalStr(t, m, s, expr, nil)
	if len(ds) != 0 {
		t.Fatalf("%s: diagnostics %v", expr, ds)
	}
	return c
}

func TestSelfDeterminedEvaluation(t *testing.T) {
	m, s := ctxScope(t, "")
	cases := []struct{ expr, want string }{
		{"8'hFF", "8'hff"},
		{"4'b1x0z", "4'b1x0z"},
		{"8'hFF + 8'h01", "8'h00"}, // wraps at its own width
		{"8'hFF + 9'h001", "9'b100000000"},
		{"4'sb1111 + 4'sb0001", "4'sh0"},
		{"(8'hFF + 8'h01) + 16'h0000", "16'h0100"},           // the inner sum is widened by the outer operator
		{"((8'hFF + 8'h01) & 8'hFF) + 16'h0000", "16'h0000"}, // ... through a nested context operator
		{"((8'hFF + 8'h01) & 9'h1FF) + 16'h0000", "16'h0100"},
		{"~(8'h0F | 8'h00) + 16'h0000", "16'hfff0"},            // ... through a unary operator
		{"(1 ? 8'hFF + 8'h01 : 8'h00) + 16'h0000", "16'h0100"}, // ... through ?:
		{"(8'hFF + 8'h01) >> 0", "8'h00"},                      // a shifted value is not widened by the shift amount
		{"((8'hFF + 8'h01) << 0) + 16'h0000", "16'h0100"},
		{"3 + 4", "32'sh00000007"},
		{"-5", "32'shfffffffb"},
		{"byte'(7) / byte'(0)", "8'sbxxxxxxxx"},
		{"byte'(7) % byte'(0)", "8'sbxxxxxxxx"},
		{"byte'(-7) / byte'(2)", "8'shfd"},
		{"byte'(-7) % byte'(3)", "8'shff"},
		{"unsigned'(byte'(-7)) / byte'(2)", "8'h7c"},
		{"unsigned'(byte'(-7)) % byte'(2)", "8'h01"},
		{"byte'(0) ** int'(-1)", "8'sbxxxxxxxx"},
		{"unsigned'(byte'(0)) ** int'(-256)", "8'bxxxxxxxx"},
		{"byte'(0) ** unsigned'(int'(-1))", "8'sh00"},
		{"byte'(1) ** 1'bx", "8'sbxxxxxxxx"},
		{"byte'(-1) ** int'(-1)", "8'shff"},
		{"7 / 2", "32'sh00000003"},
		{"-7 / 2", "32'shfffffffd"},
		{"-7 % 3", "32'shffffffff"},
		{"2 ** 10", "32'sh00000400"},
		{"{4'hF, 4'h1}", "8'hf1"},
		{"{3{2'b10}}", "6'b101010"},
		{"{2{4'ha, 4'hb}}", "16'habab"},
		{"~4'b0101", "4'ha"},
		{"&4'b1111", "1'b1"},
		{"^4'b1011", "1'b1"},
		{"~|4'b0000", "1'b1"},
		{"!4'b0100", "1'b0"},
		{"4'b1010 & 4'b0110", "4'h2"},
		{"4'b1010 | 4'b0101", "4'hf"},
		{"4'b1010 ^ 4'b0110", "4'hc"},
		{"byte'(1) << 4'b0z01", "8'sbxxxxxxxx"},
		{"byte'(1) >> 4'b00x1", "8'sbxxxxxxxx"},
		{"byte'(-2) >>> 1'bz", "8'sbxxxxxxxx"},
		{"byte'(1) <<< 1'bx", "8'sbxxxxxxxx"},
		{"(byte'(1) << 1'bx) | byte'(1)", "8'sbxxxxxxx1"},
		{"byte'(3) << bit'(1'bz)", "8'sh03"},
		{"byte'(3) << int'(2'bx1)", "8'sh06"},
		{"int'(byte'(3) << 1'bx)", "32'sh00000000"},
		{"4'bxz01 >> 1", "4'b0xz0"},
		{"8'h80 >> 7", "8'h01"},
		{"-8'sd128 >>> 7", "8'shff"},
		{"8'sh80 >>> 7", "8'shff"},
		{"8'h80 >>> 7", "8'h01"},
		{"4'b0001 << 2", "4'h4"},
		{"4'b0001 << 4", "4'h0"},
		{"1 ? 8'hFF : 16'h0", "16'h00ff"},
		{"0 ? 8'hFF : 16'h0", "16'h0000"},
		{"1'bx ? byte'(10) : byte'(9)", "8'sb000010xx"},
		{"1'bz ? byte'(-1) : shortint'(1)", "16'sbxxxxxxxxxxxxxxx1"},
		{"(1'bx ? byte'(-1) : shortint'(255)) | 16'h0", "16'h00ff"},
		{"{1'bz ? bit'(0) : bit'(1), 1'b1}", "2'bx1"},
		{"(1'bx ? byte'(10) : byte'(9)) | byte'(1)", "8'sb000010x1"},
		{"byte'(1'bx ? byte'(10) : byte'(9))", "8'sh08"},
		{"2'b1x ? byte'(10) : byte'(9)", "8'sh0a"},
		{"1'b0 ? byte'(10) : byte'(9)", "8'sh09"},
		{"1'bx ? 4'b1010 : 4'b1001", "4'b10xx"},
		{"(1'bx ? 1'sb1 : 4'sb0001) == 4'b0001", "1'b1"},
		{"(1'bz ? 4'sb0001 : 1'sb1) < 8'd2", "1'b1"},
		{"(1'bx ? 0 : 1'sb1) === 32'bx", "1'b0"},
		{"(1'bx ? 0 : 1'sb1) | 8'b0", "32'b0000000000000000000000000000000x"},
		{"(1'bx ? 1'sb1 : 4'sb0001) | 8'sb0", "8'sbxxxxxxx1"},
		{"(1'bx ? '1 : 4'sb1111) | 8'b0", "8'bxxxx1111"},
		{"(1'bz ? 2'sb1z : 4'sb0010) | 8'b0", "8'b0000001x"},
		{"(1'bx ? (1'bz ? 1'sb1 : 4'sb0001) : 3'sb001) + 8'b0", "8'h01"},
		{"(1'bz ? 1'sb1 : 4'sb0001) inside {4'sb0010, 8'h01}", "1'b1"},
		{"(1'bx ? 1'sb1 : 65'sd1) === 128'd1", "1'b1"},
		{"4'sb1111 < 4'sb0001", "1'b1"},
		{"4'sb1111 < 4'b0001", "1'b0"}, // mixed signedness compares unsigned
		{"4'b1x00 == 4'b1000", "1'bx"},
		{"4'b1x00 === 4'b1x00", "1'b1"},
		{"4'b1x00 ==? 4'b1?00", "1'b1"},
		{"3 > 2 && 2 > 1", "1'b1"},
		{"0 || 4'b0x00", "1'bx"},
		{"1 -> 0", "1'b0"},
		{"5 inside {1, [3:6]}", "1'b1"},
		{"9 inside {1, [3:6]}", "1'b0"},
		{"8'(300)", "8'sh2c"},
		{"signed'(4'hF)", "4'shf"},
		{"unsigned'(-4'sd1)", "4'hf"},
		{"$signed(4'hF)", "4'shf"},
		{"$unsigned(-1)", "32'hffffffff"},
		{"$clog2(1000)", "32'sh0000000a"},
		{"$clog2(1)", "32'sh00000000"},
		{"$bits(logic [7:0])", "32'sh00000008"},
		{"$bits(int)", "32'sh00000020"},
		{"$bits(real)", "32'sh00000040"},
		{"$countones(8'hF3)", "32'sh00000006"},
		{"$countbits(8'b1100_0x0z, 1'b1, 1'bx)", "32'sh00000003"},
		{"$countbits(8'b1100_0000, 1'b0)", "32'sh00000006"},
		{"$onehot(4'b0100)", "1'b1"},
		{"$onehot0(4'b0000)", "1'b1"},
		{"$isunknown(4'b01x0)", "1'b1"},
		{"4'hF[2]", "1'b1"},
		{"8'hA5[7:4]", "4'ha"},
		{"8'hA5[3+:4]", "4'h4"},
		{"8'hA5[7-:2]", "2'b10"},
		{"8'hA5[9]", "1'bx"},
	}
	for _, c := range cases {
		got, ds := evalStr(t, m, s, c.expr, nil)
		if len(ds) != 0 {
			t.Errorf("%s: diagnostics %v", c.expr, ds)
			continue
		}
		if got.Kind != ConstInt || got.Int.String() != c.want {
			t.Errorf("%s = %v, want %s", c.expr, got, c.want)
		}
	}
}

func TestEnumMergeInBinaryOperators(t *testing.T) {
	m, s := ctxScope(t, `
typedef enum bit [3:0] {A = 10, B = 9, Z = 0, O = 1} E;
typedef enum bit signed [3:0] {N = -2, M = -1} S;
typedef bit [3:0] bits_t;
localparam bits_t P = (1'bx ? A : B) | bit'(1);
`)
	for _, c := range []struct{ expr, want string }{
		{"{(1'bx ? A : B) | bit'(1)}", "4'b10x1"},
		{"((1'bx ? A : B) | bit'(1)) ^ bit'(1)", "4'b10x0"},
		{"(1'bx ? A : B) & bits_t'(12)", "4'h8"},
		{"(1'bx ? A : B) !== E'(8)", "1'b1"},
		{"E'(8) == (1'bx ? A : B)", "1'bx"},
		{"(1'bx ? A : B) ==? E'(8)", "1'bx"},
		{"(1'bx ? A : B) < A", "1'bx"},
		{"(1'bx ? Z : O) && O", "1'bx"},
		{"Z || (1'bz ? Z : O)", "1'bx"},
		{"A + (1'bx ? A : B)", "4'bxxxx"},
		{"A << (1'bx ? Z : O)", "4'bxxxx"},
		{"(1'bx ? A : B) << bit'(1)", "4'b0xx0"},
		{"(1'bx ? N : M) | byte'(0)", "8'sb1111111x"},
		{"(1'bx ? N : M) | unsigned'(byte'(0))", "8'b0000111x"},
		{"P", "4'h9"},
		{"bits_t'((1'bx ? A : B) | bit'(1))", "4'h9"},
	} {
		got := mustEval(t, m, s, c.expr)
		if got.Kind != ConstInt || got.Int.String() != c.want {
			t.Errorf("%s = %v, want %s", c.expr, got, c.want)
		}
	}
}

func TestEnumMergeInUnaryOperators(t *testing.T) {
	m, s := ctxScope(t, `
typedef enum bit [3:0] {A = 10, B = 9, Z = 0, O = 1} E;
typedef enum bit signed [3:0] {N = -2, M = -1} S;
typedef bit [3:0] bits_t;
localparam bits_t P = ~(1'bx ? A : B);
`)
	for _, c := range []struct{ expr, want string }{
		{"+(1'bx ? A : B)", "4'b10xx"},
		{"-(1'bx ? A : B)", "4'bxxxx"},
		{"~((1'bx ? A : B) | bit'(1))", "4'b01x0"},
		{"(~(1'bx ? A : B)) | bit'(1)", "4'b01x1"},
		{"!(1'bx ? Z : O)", "1'bx"},
		{"|(1'bx ? Z : O)", "1'bx"},
		{"&(1'bx ? N : M)", "1'bx"},
		{"^(1'bx ? A : B)", "1'bx"},
		{"~&(1'bx ? A : B)", "1'b1"},
		{"~(1'bx ? N : M) | byte'(0)", "8'sb0000000x"},
		{"~(1'bx ? N : M) | unsigned'(byte'(0))", "8'b1111000x"},
		{"P", "4'h4"},
		{"bits_t'(~(1'bx ? A : B))", "4'h4"},
	} {
		got := mustEval(t, m, s, c.expr)
		if got.Kind != ConstInt || got.Int.String() != c.want {
			t.Errorf("%s = %v, want %s", c.expr, got, c.want)
		}
	}
}

func TestShortrealPrecision(t *testing.T) {
	m, s := ctxScope(t, `
localparam shortreal P = 16777217.0;
typedef shortreal single;
localparam single Q = 64'h1000001000000001;
function automatic real arg(input shortreal x);
	return x;
endfunction
function automatic shortreal ret();
	return 16777217.0;
endfunction
`)
	for expr, want := range map[string]float64{
		"P":                                    16777216.0,
		"Q":                                    0x1.000002p60,
		"real'(0 ? {150000{8'h41}} : 4'b10x1)": 9,
		"shortreal'(0 ? {150000{8'h41}} : 4'b10z1)":              9,
		"shortreal'(0 ? {150000{8'h41}} : 64'h1000001000000001)": 0x1.000002p60,
		"shortreal'({150000{8'h41}})":                            math.Inf(1),
		"shortreal'({{149999{8'h00}}, 64'h1000001000000001})":    0x1.000002p60,
		"shortreal'(16777217)":                                   16777216.0,
		"arg(16777217.0)":                                        16777216.0,
		"ret()":                                                  16777216.0,
		"shortreal'(1.5e-45)":                                    0x1p-149,
		"shortreal'(1.0e40)":                                     math.Inf(1),
		"shortreal'(-1.0e-50)":                                   math.Copysign(0, -1),
		"real'(16777217.0)":                                      16777217.0,
	} {
		got := mustEval(t, m, s, expr)
		if got.Kind != ConstReal || math.Float64bits(got.Real) != math.Float64bits(want) {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

func TestShortrealArithmetic(t *testing.T) {
	m, s := ctxScope(t, `
typedef shortreal single;
localparam single S = 1.0;
localparam single T = 1.5;
localparam real R = S + 16777217;
function automatic real result(input int i);
	return S + i;
endfunction
`)
	for _, op := range []string{"+", "-", "*", "/", "**"} {
		for _, tc := range []struct {
			x, y string
			want Type
		}{
			{"S", "3", typeShortr}, {"3", "S", typeShortr},
			{"S", "T", typeShortr}, {"S", "3.0", typeReal},
			{"3.0", "S", typeReal}, {"S", "realtime'(3)", typeReal},
		} {
			expr := tc.x + op + tc.y
			be, ds := m.Bind(s, parseExprText(t, expr))
			n, ok := be.(*BBinary)
			if len(ds) != 0 || !ok || !Matches(n.Type(), tc.want) || !Matches(n.OperandType, tc.want) {
				t.Errorf("%s bound as %v with %v, want %v", expr, be, ds, tc.want)
			}
		}
	}
	for expr, want := range map[string]float64{
		"S + 16777217":             16777216,
		"16777217 + S":             16777216,
		"S - 16777217":             -16777215,
		"16777217 - S":             16777215,
		"T * 16777217":             25165824,
		"16777217 * T":             25165824,
		"S / 3":                    0.3333333432674408,
		"16777217 / S":             16777216,
		"S ** {150000{8'h41}}":     1,
		"S + shortreal'(16777216)": 16777216,
		"T ** 3":                   3.375,
		"3 ** T":                   5.196152210235596,
		"16777217 ** S":            16777216,
		"T ** (3/2)":               1.5,
		"3 ** 0.5":                 math.Sqrt(3),
		"T ** 0.5":                 math.Sqrt(1.5),
		"S + 16777217.0":           16777218,
		"S + (7/2)":                4,
		"S + 8'b1xz1":              10,
		"S + 64'h1000001000000001": 0x1.000002p60,
		"S + 16777217 - 16777216":  0,
		"real'(S + 16777217)":      16777216,
		"1.0 + (S + 16777217)":     16777217,
		"R":                        16777216,
		"result(16777217)":         16777216,
	} {
		if got := mustEval(t, m, s, expr); got.Kind != ConstReal || got.Real != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

func TestConditionalRealAndShortreal(t *testing.T) {
	m, s := ctxScope(t, `
typedef shortreal single;
localparam single S = 1.5;
bit sel;
int i;
single v;
function automatic real result(input bit x);
	return x ? S : 16777217;
endfunction
`)
	for expr, want := range map[string]Type{
		"sel ? i : v":   typeShortr,
		"sel ? v : i":   typeShortr,
		"sel ? v : S":   typeShortr,
		"sel ? v : 1.0": typeReal,
		"sel ? 1.0 : v": typeReal,
	} {
		be, ds := m.Bind(s, parseExprText(t, expr))
		if len(ds) != 0 || !Matches(be.Type(), want) {
			t.Errorf("%s bound as %v with %v, want %v", expr, be, ds, want)
		}
	}
	for expr, want := range map[string]float64{
		"1'bx ? 4'b10x1 : 9.0":                     9,
		"1'bz ? -7.0 : 4'sb10z1":                   -7,
		"1'bx ? 4'b10x1 : 1.0":                     0,
		"1'bz ? shortreal'(9) : 4'b10z1":           9,
		"1 ? 4'b10x1 : 1.0":                        9,
		"0 ? 1.0 : 4'sb10z1":                       -7,
		"1'bx ? 1.0 : 2.0":                         0,
		"1'bz ? 2 : 1.0":                           0,
		"1'bx ? 1.5 : 1.5":                         1.5,
		"1'bz ? -2.0 : -2":                         -2,
		"1'bx ? S : 1.5":                           1.5,
		"1'bz ? shortreal'(16777217) : 16777217.0": 0,
		"1 ? 1.0 : 2.0":                            1,
		"0 ? 1.0 : 2.0":                            2,
		"1'bx ? shortreal'(16777216) : 16777217":   16777216,
		"1'bz ? 1 : S":                             0,
		"0 ? S : 16777217":                         16777216,
		"1 ? -16777217 : S":                        -16777216,
		"1 ? S : 16777217":                         1.5,
		"0 ? 16777217 : S":                         1.5,
		"1 ? 16777217.0 : S":                       16777217,
		"real'(0 ? S : 16777217)":                  16777216,
		"1 ? (0 ? S : 16777217) : 1.0":             16777216,
		"result(0)":                                16777216,
	} {
		if got := mustEval(t, m, s, expr); got.Kind != ConstReal || got.Real != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

func TestShortrealConversions(t *testing.T) {
	m, s := ctxScope(t, "")
	for expr, want := range map[string]string{
		"1.0":                                    "32'h3f800000",
		"-2.5":                                   "32'hc0200000",
		"-0.0":                                   "32'h80000000",
		"16777217.0":                             "32'h4b800000",
		"64'h1000001000000001":                   "32'h5d800001",
		"8'b10xz0001":                            "32'h43010000",
		"$bitstoshortreal(16'shffff)":            "32'hffffffff",
		"$bitstoshortreal('1)":                   "32'hffffffff",
		"$bitstoshortreal(64'h123456783f800000)": "32'h3f800000",
	} {
		got := mustEval(t, m, s, "$shortrealtobits("+expr+")")
		if got.Kind != ConstInt || got.Int.String() != want {
			t.Errorf("bits of %s = %v, want %s", expr, got, want)
		}
	}
	for expr, want := range map[string]float64{
		"32'h3f800000": 1,
		"32'hc0200000": -2.5,
		"32'h00000001": 0x1p-149,
		"32'h3f80xxzz": 1,
		"8'hff + 8'h1": 0x1p-141,
	} {
		got := mustEval(t, m, s, "$bitstoshortreal("+expr+")")
		if got.Kind != ConstReal || got.Real != want {
			t.Errorf("value of %s = %v, want %v", expr, got, want)
		}
	}
	for _, bits := range []string{"00000000", "80000000", "00000001", "7f7fffff", "7f800000", "ff800000", "7fc12345", "ff812345"} {
		want := "32'h" + bits
		got := mustEval(t, m, s, "$shortrealtobits($bitstoshortreal("+want+"))")
		if got.Kind != ConstInt || got.Int.String() != want {
			t.Errorf("%s round trip = %v", want, got)
		}
	}
}

func TestMathAndConversionArity(t *testing.T) {
	m, s := ctxScope(t, "")
	for _, group := range []struct {
		clause  string
		names   string
		valid   string
		invalid []string
	}{
		{"20.5", "$itor $rtoi $realtobits $bitstoreal $shortrealtobits $bitstoshortreal", "(1)", []string{"()", "(1, 2)", "(1,)"}},
		{"11.7", "$signed $unsigned", "(1)", []string{"()", "(1, 2)", "(1,)"}},
		{"20.8.1", "$clog2", "(1)", []string{"()", "(1, 2)", "(1,)"}},
		{"20.8.2", "$ln $log10 $exp $sqrt $floor $ceil $sin $cos $tan $asin $acos $atan $sinh $cosh $tanh $asinh $acosh $atanh", "(1)", []string{"()", "(1, 2)", "(1,)"}},
		{"20.8.2", "$pow $atan2 $hypot", "(1, 2)", []string{"()", "(1)", "(1, 2, 3)", "(, 2)", "(1,)", "(,)"}},
	} {
		for _, name := range strings.Fields(group.names) {
			if got := mustEval(t, m, s, name+group.valid); got.Invalid() {
				t.Errorf("%s%s did not produce a constant", name, group.valid)
			}
			for _, args := range group.invalid {
				expr := name + args
				got, ds := evalStr(t, m, s, expr, nil)
				if !got.Invalid() || len(ds) != 1 || ds[0].Code != diag.CodeArgumentCount || ds[0].Clause != group.clause {
					t.Errorf("%s = %v, diagnostics %v, want only an argument count error (LRM %s)", expr, got, ds, group.clause)
				}
			}
		}
	}
}

func TestOmittedNamedMathArgument(t *testing.T) {
	m, s := ctxScope(t, "")
	for _, expr := range []string{"$acos(.x())", "$atan2(.y(1.0), .x())"} {
		got, ds := evalStr(t, m, s, expr, nil)
		if !got.Invalid() || len(ds) != 1 || ds[0].Code != diag.CodeArgumentCount || ds[0].Clause != "20.8.2" {
			t.Errorf("%s = %v, diagnostics %v, want only an argument count error (LRM 20.8.2)", expr, got, ds)
		}
	}
}

func TestBadMathArityReportsArgumentEvaluationErrors(t *testing.T) {
	m, s := ctxScope(t, "")
	got, ds := evalStr(t, m, s, "$sin($signed(1.5), 2.0)", nil)
	var count, operand bool
	for _, d := range ds {
		count = count || d.Code == diag.CodeArgumentCount && d.Clause == "20.8.2"
		operand = operand || d.Code == diag.CodeNotConstant && strings.Contains(d.Message, "$signed")
	}
	if !got.Invalid() || len(ds) != 2 || !count || !operand {
		t.Fatalf("got %v, diagnostics %v, want both the arity and operand errors", got, ds)
	}
}

func TestRealStringAndMixedEvaluation(t *testing.T) {
	m, s := ctxScope(t, "")
	reals := map[string]float64{
		"1.5 * 2": 3, "1 + 0.5": 1.5, "7.0 / 2": 3.5, "2.0 ** 3": 8, "$sqrt(16.0)": 4, "$itor(3)": 3,
		"$pow(2.0, 10.0)": 1024, "-(1.5)": -1.5, "$floor(2.7)": 2, "$ceil(2.1)": 3, "1e3": 1000, "1_0.5": 10.5,
		"$bitstoreal($realtobits(2.5))": 2.5,
	}
	for expr, want := range reals {
		got, ds := evalStr(t, m, s, expr, nil)
		if len(ds) != 0 || got.Kind != ConstReal || got.Real != want {
			t.Errorf("%s = %v (%v), want %v", expr, got, ds, want)
		}
	}
	ints := map[string]string{
		"$rtoi(3.9)": "32'sh00000003", "$rtoi(-3.9)": "32'shfffffffd", "1.5 > 1": "1'b1", "2.0 == 2": "1'b1",
		"1.5 < 1.25": "1'b0", "int'(3.5)": "32'sh00000004", "int'(2.5)": "32'sh00000003",
	}
	for expr, want := range ints {
		got, ds := evalStr(t, m, s, expr, nil)
		if len(ds) != 0 || got.Kind != ConstInt || got.Int.String() != want {
			t.Errorf("%s = %v (%v), want %s", expr, got, ds, want)
		}
	}
	if got := mustEval(t, m, s, `"ab" == "ab"`); got.Int.String() != "1'b1" {
		t.Errorf("string equality: %v", got)
	}
	// A string literal in an expression is an integral value; it becomes a
	// string when assigned to one.
	if got := mustEval(t, m, s, `"hi\n"`); got.Kind != ConstInt || got.Int.String() != "24'h68690a" {
		t.Errorf("string literal: %v", got)
	}
	if got, _ := m.EvalAssign(s, String, parseExprText(t, `"hi\n"`), nil); got.Kind != ConstString || got.Str != "hi\n" {
		t.Errorf("string literal assigned to a string: %v", got)
	}
	if got := mustEval(t, m, s, `$typename(int)`); got.Str != "int" {
		t.Errorf("$typename: %v", got)
	}
}

func TestAssignmentContextWidensOperands(t *testing.T) {
	m, s := ctxScope(t, "")
	eval := func(target Type, expr string) string {
		t.Helper()
		be, ds := m.BindAssign(s, target, parseExprText(t, expr))
		if len(ds) != 0 {
			t.Fatalf("%s: %v", expr, ds)
		}
		c, ds := m.EvalBound(be, nil)
		if len(ds) != 0 {
			t.Fatalf("%s: %v", expr, ds)
		}
		return c.Int.String()
	}
	bit16 := Vector(BaseBit, false, Range{15, 0})
	bit64 := Vector(BaseBit, false, Range{63, 0})
	// An 8-bit sum carried into a 16-bit target keeps its carry.
	if got := eval(bit16, "8'hFF + 8'h01"); got != "16'h0100" {
		t.Errorf("sum in a 16-bit context = %s", got)
	}
	// Context does not reach through a concatenation or a comparison.
	if got := eval(bit16, "{8'hFF + 8'h01}"); got != "8'h00" {
		t.Errorf("concat operand stays self-determined: %s", got)
	}
	if got := eval(bit16, "(8'hFF + 8'h01) == 8'h00"); got != "1'b1" {
		t.Errorf("comparison operands are sized to each other only: %s", got)
	}
	if got := eval(bit64, "1 << 40"); got != "64'sh0000010000000000" {
		t.Errorf("shift widened by context: %s", got)
	}
	if got := eval(bit16, "~8'h0F"); got != "16'hfff0" {
		t.Errorf("~ widened by context: %s", got)
	}
	if got := eval(bit16, "1 ? 8'hFF : 8'h00"); got != "16'h00ff" {
		t.Errorf("?: widened by context: %s", got)
	}
	// An unbased unsized literal fills the context.
	if got := eval(bit16, "'1"); got != "16'hffff" {
		t.Errorf("'1 = %s", got)
	}
	if got := eval(bit16, "'x"); got != "16'bxxxxxxxxxxxxxxxx" {
		t.Errorf("'x = %s", got)
	}
	// The sign of the context does not change how the operands extend: a
	// negative signed operand sign-extends only if the whole expression is signed.
	sbit16 := Vector(BaseBit, true, Range{15, 0})
	if got := eval(sbit16, "4'sb1111 + 4'sb0000"); got != "16'shffff" {
		t.Errorf("signed extension: %s", got)
	}
	if got := eval(sbit16, "4'sb1111 + 4'b0000"); got != "16'h000f" {
		t.Errorf("one unsigned operand makes the sum unsigned: %s", got)
	}
	// Real targets leave integer operands alone.
	be, _ := m.BindAssign(s, typeReal, parseExprText(t, "1 + 2"))
	if c, _ := m.EvalBound(be, nil); c.Kind != ConstInt {
		t.Errorf("the integer sum is computed as an integer, then converted: %v", c)
	}
}

func TestBoundTypes(t *testing.T) {
	m, s := ctxScope(t, "typedef enum {A, B} e_t; typedef struct packed {logic [3:0] hi; bit [3:0] lo;} s_t;")
	_ = s
	m2, c := model(t, `typedef enum {A, B} e_t;
typedef struct packed {logic [3:0] hi; bit [3:0] lo;} s_t;
typedef struct {int x; string name;} u_t;
class C; int f; function int get(); return f; endfunction endclass
module top;
  logic [7:0] v; bit signed [3:0] sb; int i; real r; string str; e_t e; s_t st; u_t us; C obj;
  localparam int unsigned W = 4; localparam s_t SP = '{hi: 4'd3, lo: 4'd5};
  int arr[4]; logic [3:0][7:0] pk; int q[$]; int aa[string]; int dyn[];
  function logic [15:0] f(int x); return 0; endfunction
endmodule`)
	_ = m
	top := defScope(t, m2, c, "top")
	cases := map[string]string{
		"v": "logic [7:0]", "sb": "bit signed [3:0]", "i": "int", "r": "real", "str": "string", "e": "e_t", "st": "s_t",
		"v + i": "logic [31:0]", "v + sb": "logic [7:0]", "sb + sb": "bit signed [3:0]", "v & 4'hF": "logic [7:0]",
		"v ? sb : sb": "logic signed [3:0]", "i ? sb : sb": "bit signed [3:0]",
		"v ? e : e": "e_t", "v ? us : us": "u_t", "v ? r : i": "real",
		"sb / sb": "logic signed [3:0]", "sb % i": "logic signed [31:0]", "r / i": "real",
		"sb ** i": "logic signed [3:0]", "sb ** W": "bit signed [3:0]", "sb ** v": "logic signed [3:0]", "sb ** r": "real",
		"sb >>> v": "logic signed [3:0]", "sb >>> i": "bit signed [3:0]",
		"v == 8'h0": "logic", "v === 8'h0": "bit", "v && i": "logic", "!i": "bit", "&v": "logic", "~v": "logic [7:0]",
		"{v, v}": "logic [15:0]", "{v, sb}": "logic [11:0]", "{3{sb}}": "bit [11:0]", "v[0]": "logic", "v[3:0]": "logic [3:0]",
		"v[2+:3]": "logic [2:0]", "arr[1]": "int", "pk[1]": "logic [7:0]", "pk[1][2]": "logic", "q[0]": "int", "aa[\"k\"]": "int",
		"dyn[2]": "int", "st.hi": "logic [3:0]", "st.lo": "bit [3:0]", "us.name": "string", "us.x": "int", "obj.f": "int",
		"obj.get()": "int", "f(1)": "logic [15:0]", "arr.size()": "int", "q.size()": "int", "str.len()": "int", "q.sum()": "int",
		"e.name()": "string", "r * 2": "real", "r > 1": "logic", "i ? v : sb": "logic [7:0]", "$signed(v)": "logic signed [7:0]",
		"$unsigned(sb)": "bit [3:0]", "$bits(v)": "int", "$clog2(i)": "int", "8'(i)": "bit signed [7:0]", "int'(r)": "int", "e_t'(1)": "e_t", "W'(v)": "logic [3:0]",
		"SP.hi'(sb)": "bit signed [2:0]", "$clog2(16)'(v)": "logic [3:0]",
		"str + str": "<invalid>",
		// A replication of zero is ignored beside other operands, and alone
		// is no operand at all (LRM 11.4.12.1).
		"{{0{v}}, sb}": "bit [3:0]", "{0{v}}": "<invalid>", "{{0{v}}, {0{v}}}": "<invalid>", "{{W-4{v}}, v}": "logic [7:0]",
		// One of strings is the empty string (LRM Table 6-9), which makes a
		// string of what is around it only if an operand has that type.
		"{0{str}}": "string", "{0{\"ab\"}}": "string", "{W-4{\"ab\"}}": "string", "{{0{\"ab\"}}}": "string", "{2{{0{\"ab\"}}}}": "string",
		"{v, {0{\"ab\"}}}": "logic [7:0]", "{\"x\", {0{\"ab\"}}}": "bit [7:0]", "{\"x\", {0{str}}}": "string",
	}
	for expr, want := range cases {
		be, ds := m2.Bind(top, parseExprText(t, expr))
		got := be.Type().String()
		if got != want {
			t.Errorf("type of %s = %s, want %s (diags %v)", expr, got, want, ds)
		}
	}
}

func TestBindDiagnostics(t *testing.T) {
	m, c := model(t, `typedef enum {A, B} e_t;
class C; endclass
class D; endclass
module top; logic [7:0] v; e_t e; int i; string s; C co; D dd; real r; endmodule`)
	top := defScope(t, m, c, "top")
	cases := []struct{ expr, code string }{
		{"nosuch + 1", diag.CodeUndeclared},
		{"v + nosuch", diag.CodeUndeclared},
		{"nosuch(1)", ""}, // may be a task or function above top (LRM 23.8.1): elaboration's to say
		{"co.missing", diag.CodeUndeclared},
		{"co == dd", diag.CodeIncompatibleTypes},
		{"s + 1", diag.CodeIncompatibleTypes},
		{"r % 2", ""}, // real modulus: tolerated at this layer
		{"v ? co : i", diag.CodeIncompatibleTypes},
		{"C'(1)", diag.CodeIncompatibleTypes},
		{"pkg::x", diag.CodeUndeclared},
	}
	for _, tc := range cases {
		_, ds := m.Bind(top, parseExprText(t, tc.expr))
		if tc.code == "" {
			continue
		}
		found := false
		for _, d := range ds {
			found = found || d.Code == tc.code
		}
		if !found {
			t.Errorf("%s: want a %s diagnostic, got %v", tc.expr, tc.code, ds)
		}
	}
	// Invalid operands cause one diagnostic, not a cascade.
	_, ds := m.Bind(top, parseExprText(t, "(nosuch + 1) * (nosuch2 - 3) == v"))
	if len(ds) != 2 {
		t.Errorf("a cascade of diagnostics: %v", ds)
	}
	// Assignment checks.
	check := func(target Type, expr, code string) {
		t.Helper()
		_, ds := m.BindAssign(top, target, parseExprText(t, expr))
		var got string
		if len(ds) > 0 {
			got = ds[0].Code
		}
		if got != code {
			t.Errorf("assign %s <- %s: code %q, want %q (%v)", target, expr, got, code, ds)
		}
	}
	var enum, class, str Type
	enum, _ = m.TypeOf(top.syms["e"])
	class, _ = m.TypeOf(top.syms["co"])
	str = String
	check(enum, "e", "")
	check(enum, "0", diag.CodeCastRequired)
	check(typeInt, "e", "")
	check(typeInt, "r", "")
	check(typeReal, "1", "")
	check(str, `"text"`, "")
	check(typeInt, "s", diag.CodeCastRequired)
	check(class, "null", "")
	check(class, "dd", diag.CodeIncompatibleTypes)
	check(Invalid, "v", "") // an unresolved target is not blamed again
}

func TestParameters(t *testing.T) {
	m, c := model(t, `typedef enum {RED, GREEN = 5, BLUE} color_t;
module top #(parameter W = 8, parameter real R = 1, parameter byte B = 300, parameter string S = "hi");
  localparam D = W * 2;
  localparam [D-1:0] ALL = '1;
  localparam int E = $clog2(D) + 1;
  localparam color_t C0 = BLUE;
  localparam A = B_LATE;
  localparam B_LATE = 3;
  localparam CYC1 = CYC2 + 1;
  localparam CYC2 = CYC1 + 1;
  localparam SELF = SELF;
  localparam NOVAL;
  logic [W-1:0] v;
  logic [D-1:0] [3:0] pk;
endmodule`)
	top := defScope(t, m, c, "top")
	val := func(name string, env *Env) (Const, []diag.Diagnostic) {
		t.Helper()
		sym, ok := top.Own(name)
		if !ok {
			t.Fatalf("no parameter %s", name)
		}
		return m.ParamValue(sym, env)
	}
	str := func(name string, env *Env) string {
		c, ds := val(name, env)
		if len(ds) != 0 {
			t.Fatalf("%s: %v", name, ds)
		}
		return c.String()
	}
	for name, want := range map[string]string{
		"W": "32'sh00000008", "D": "32'sh00000010", "ALL": "16'hffff", "E": "32'sh00000005", "A": "32'sh00000003",
		"B": "8'sh2c", "S": `"hi"`, "R": "1",
	} {
		if got := str(name, nil); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
	if got := str("C0", nil); got != "32'sh00000006" {
		t.Errorf("enum parameter = %s", got)
	}
	// Overrides flow through dependent parameters.
	w, _ := top.Own("W")
	env := &Env{Params: map[*Symbol]Const{w: intConst(svint.FromInt64(32, 4))}}
	if got := str("D", env); got != "32'sh00000008" {
		t.Errorf("D with W=4 is %s", got)
	}

	// Problems.
	for _, name := range []string{"CYC1", "SELF"} {
		_, ds := val(name, nil)
		if len(ds) == 0 || ds[0].Code != diag.CodeCircularParameter {
			t.Errorf("%s: want a circular-parameter error, got %v", name, ds)
		}
	}
	if _, ds := val("NOVAL", nil); len(ds) == 0 || ds[0].Code != diag.CodeNotConstant {
		t.Errorf("NOVAL: %v", ds)
	}
	// Dimensions are evaluated: logic [W-1:0] is 8 bits wide.
	v, _ := m.TypeOf(top.syms["v"])
	if v.String() != "logic [7:0]" {
		t.Errorf("v has type %s", v)
	}
	pk, _ := m.TypeOf(top.syms["pk"])
	if pk.String() != "logic [3:0] [15:0]" {
		t.Errorf("pk has type %s", pk)
	}
}

func TestEnumValues(t *testing.T) {
	m, c := model(t, `typedef enum {RED, GREEN = 5, BLUE} color_t;
typedef enum logic [3:0] {X0 = 4'hA, X1, X2} wide_t;
typedef enum bit [1:0] {Z0, Z1, Z2, Z3} narrow_t;
module top; color_t c; wide_t w; endmodule`)
	top := defScope(t, m, c, "top")
	for expr, want := range map[string]string{
		"RED": "32'sh00000000", "GREEN": "32'sh00000005", "BLUE": "32'sh00000006",
		"X0": "4'ha", "X1": "4'hb", "X2": "4'hc", "Z3": "2'b11",
		"$bits(color_t)": "32'sh00000020", "$bits(wide_t)": "32'sh00000004", "$bits(narrow_t)": "32'sh00000002",
		"BLUE + 1": "32'sh00000007", "GREEN == 5": "1'b1",
	} {
		got, ds := m.Eval(top, parseExprText(t, expr), nil)
		if len(ds) != 0 || got.Kind != ConstInt || got.Int.String() != want {
			t.Errorf("%s = %v (%v), want %s", expr, got, ds, want)
		}
	}
	et, _ := m.TypeOf(top.syms["c"])
	if en, ok := Resolve(et).(*Enum); !ok || len(en.Members) != 3 || en.Name != "color_t" {
		t.Errorf("c has type %v", et)
	}
}

func TestTypeResolution(t *testing.T) {
	m, c := model(t, `package pk; typedef logic [3:0] nib_t; class PC; endclass endpackage
typedef int word_t;
typedef word_t alias2_t;
typedef struct packed { logic [3:0] a; bit [11:0] b; } pkt_t;
typedef union packed { logic [7:0] raw; struct packed {logic [3:0] hi, lo;} nib; } u_t;
class Base; endclass
class Derived extends Base; endclass
interface bus; endinterface
module top #(parameter type T = int, parameter N = 4) (bus ifc, bus.mp mpi);
  word_t w; alias2_t a2; pkt_t pkt; u_t un; Base base; Derived der; pk::nib_t nib; pk::PC pcls;
  virtual bus vif; T tparam;
  struct packed { logic x; logic [2:0] y; } anon1, anon2;
  enum {E1, E2} ev1, ev2;
  logic [N-1:0] lv; logic [1:0][N-1:0] md; int ua[N]; int ub[2][3]; int qu[$]; int qb[$:9]; int da[]; int as[string]; int aw[*]; int ac[word_t];
  wire [3:0] nw; reg signed [7:0] rs; wire w1;
endmodule`)
	top := defScope(t, m, c, "top")
	typeOf := func(name string) Type {
		t.Helper()
		sym, ok := top.Own(name)
		if !ok {
			t.Fatalf("no symbol %s", name)
		}
		ty, ds := m.TypeOf(sym)
		if len(ds) != 0 {
			t.Fatalf("%s: %v", name, ds)
		}
		return ty
	}
	str := map[string]string{
		"w": "word_t", "a2": "alias2_t", "pkt": "pkt_t", "base": "Base", "der": "Derived", "nib": "nib_t", "pcls": "PC",
		"vif": "virtual bus", "ifc": "virtual bus", "mpi": "virtual bus.mp", "tparam": "T",
		"lv": "logic [3:0]", "md": "logic [3:0] [1:0]", "ua": "int [0:3]", "ub": "int [0:2] [0:1]", "qu": "int [$]", "qb": "int [$:9]",
		"da": "int []", "as": "int [string]", "aw": "int [*]", "ac": "int [word_t]", "nw": "logic [3:0]", "rs": "reg signed [7:0]", "w1": "logic",
	}
	for name, want := range str {
		if got := typeOf(name).String(); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
	if !Matches(typeOf("w"), typeInt) || !Matches(typeOf("a2"), typeOf("w")) || !Equivalent(typeOf("a2"), typeInt) {
		t.Error("typedef chains match their target")
	}
	d, b := typeOf("der").(*Class), typeOf("base").(*Class)
	if d.Super != b || typeOf("base") != Type(b) {
		t.Errorf("classes: %v super %v", d, d.Super)
	}
	if Assignment(b, d) != Assignable || Assignment(d, b) != CastRequired {
		t.Error("class assignment through resolved types")
	}
	if n, _ := Bits(typeOf("pkt")); n != 16 {
		t.Errorf("$bits(pkt_t) = %d", n)
	}
	if n, _ := Bits(typeOf("un")); n != 8 {
		t.Errorf("$bits(u_t) = %d", n)
	}
	// Two declarators share one anonymous type; two declarations do not.
	if typeOf("anon1") != typeOf("anon2") || typeOf("ev1") != typeOf("ev2") {
		t.Error("one anonymous aggregate for \"struct {...} a, b;\"")
	}
	if n, _ := Bits(typeOf("anon1")); n != 4 {
		t.Errorf("anon struct is %d bits", n)
	}
	if tp, ok := typeOf("tparam").(*TypeParam); !ok || tp.Name != "T" {
		t.Errorf("type parameter: %v", typeOf("tparam"))
	}
	// Resolving a type name that does not exist is reported once.
	_, ds := m.ResolveType(top, &ast.Type{Name: "no_such_t"})
	if len(ds) != 1 || ds[0].Code != diag.CodeUndeclared {
		t.Errorf("unknown type: %v", ds)
	}
	_, ds = m.ResolveType(top, &ast.Type{Name: "w"})
	if len(ds) != 1 || ds[0].Code != diag.CodeInvalidType {
		t.Errorf("a variable is not a type: %v", ds)
	}
	if got, _ := m.ResolveType(top, nil); got != Invalid {
		t.Error("nil type")
	}
}

func TestEvaluationLimitsAndErrors(t *testing.T) {
	m, s := ctxScope(t, "int v; localparam P = 1;")
	// A variable is not a constant.
	if _, ds := evalStr(t, m, s, "v + 1", nil); len(ds) == 0 || ds[0].Code != diag.CodeNotConstant {
		t.Errorf("variable in a constant expression: %v", ds)
	}
	// In a module, a call no scope declares may be of a task or function above
	// the instance (LRM 23.8.1), which only elaboration can tell; in $unit,
	// which has nothing above it, it is reported.
	us, _ := m.UnitScope("t.sv")
	if _, ds := evalStr(t, m, us, "undefined_fn(1)", nil); len(ds) == 0 {
		t.Error("unknown function")
	}
	if _, ds := evalStr(t, m, s, "$random", nil); len(ds) == 0 || ds[0].Code != diag.CodeNotConstant {
		t.Errorf("$random is not constant: %v", ds)
	}
	// The step budget stops a large expression.
	big := strings.Repeat("P + ", 200) + "P"
	if _, ds := evalStr(t, m, s, big, &Env{MaxSteps: 100}); len(ds) == 0 || ds[0].Code != diag.CodeConstantLimit {
		t.Errorf("step limit: %v", ds)
	}
	if c, ds := evalStr(t, m, s, big, nil); len(ds) != 0 || c.Int.String() != "32'sh000000c9" {
		t.Errorf("without the limit: %v %v", c, ds)
	}
	// Deep nesting is bounded, not a stack overflow.
	deep := strings.Repeat("(", 600) + "1" + strings.Repeat(")", 600)
	toks, _ := preprocessor.Preprocess("d.sv", deep, nil)
	if e, _ := parser.ParseExpr(toks); e != nil {
		m.Eval(s, e, nil)
	}
	deepNeg := strings.Repeat("-", 450) + "1"
	toks, _ = preprocessor.Preprocess("d.sv", deepNeg, nil)
	if e, _ := parser.ParseExpr(toks); e != nil {
		if _, ds := m.Eval(s, e, nil); len(ds) == 0 {
			t.Error("a 450-deep expression should hit the bind depth limit")
		}
	}
	// Replication with a huge or negative count.
	for _, expr := range []string{"{0{1'b1}}", "{-1{1'b1}}", "{100000000{8'hFF}}"} {
		evalStr(t, m, s, expr, nil)
	}
}

func TestWalkBound(t *testing.T) {
	m, s := ctxScope(t, "localparam P = 2;")
	be, _ := m.Bind(s, parseExprText(t, "P ? {2{4'hA}} + 1 : 8'(3)"))
	var kinds []string
	WalkBound(be, func(n BoundExpr) bool {
		switch n.(type) {
		case *BName:
			kinds = append(kinds, "name")
		case *BLiteral:
			kinds = append(kinds, "lit")
		case *BReplicate:
			kinds = append(kinds, "rep")
		case *BCast:
			kinds = append(kinds, "cast")
		}
		return true
	})
	if strings.Join(kinds, ",") != "name,lit,rep,lit,lit,cast,lit" && strings.Join(kinds, ",") != "name,rep,lit,lit,lit,cast,lit" {
		t.Errorf("walk order: %v", kinds)
	}
	count := 0
	WalkBound(be, func(BoundExpr) bool { count++; return false })
	if count != 1 {
		t.Errorf("returning false must stop the descent, visited %d", count)
	}
	WalkBound(nil, func(BoundExpr) bool { t.Error("nil"); return true })
}

// Every variable, port, argument and parameter in the vendored files gets a
// type, and every parameter a value, without panicking; most resolve cleanly
// (the rest depend on UVM, on macros the corpus leaves undefined, or on
// constructs this layer does not model).
func TestCorpusTypesAndParameters(t *testing.T) {
	var typed, invalid, params, paramOK int
	if _, err := os.Stat("../compliance"); err != nil {
		t.Skip("the compliance suites are not part of the released module")
	}
	err := filepath.WalkDir("../compliance/suites/sv-tests", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".sv" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		toks, _ := preprocessor.Preprocess(path, string(data), nil)
		f, _ := parser.Parse(path, toks)
		c := NewCompilation(Options{})
		c.AddFile(f)
		m := c.Model()
		var visit func(s *Scope, depth int)
		visit = func(s *Scope, depth int) {
			if depth > 100 {
				return
			}
			for _, sym := range s.Symbols() {
				switch sym.Kind {
				case SymVariable, SymNet, SymPort, SymArg, SymParameter:
					typed++
					if ty, _ := m.TypeOf(sym); IsInvalid(ty) {
						invalid++
					}
				}
				if sym.Kind == SymParameter {
					params++
					if _, ds := m.ParamValue(sym, &Env{MaxSteps: 10000}); len(ds) == 0 {
						paramOK++
					}
				}
				if sym.Child != nil {
					visit(sym.Child, depth+1)
				}
			}
		}
		for _, u := range c.Units() {
			visit(m.units[u], 0)
		}
		for _, def := range c.Definitions() {
			if s, ok := m.DefinitionScope(def); ok {
				visit(s, 0)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d typed symbols (%d invalid), %d parameters (%d evaluated cleanly)", typed, invalid, params, paramOK)
	if typed < 2000 || params < 100 {
		t.Fatalf("too few symbols: %d typed, %d parameters", typed, params)
	}
	if invalid*10 > typed {
		t.Errorf("%d of %d symbols have no type", invalid, typed)
	}
	if paramOK*10 < params*7 {
		t.Errorf("only %d of %d parameters evaluate", paramOK, params)
	}
}

// FuzzBind types and evaluates every declaration of arbitrary source.
func FuzzBind(f *testing.F) {
	// Text wider than a vector, as a string and as an integral value (LRM 5.9, 6.16).
	f.Add("module m; localparam string S = {200000{\"a\"}}; localparam P = {200000{\"a\"}}; int i; string s; logic [7:0] v = P; bit w = P == S; string t = {i{\"ab\"}}; string u = {i{S, 8'h1}}; int x = {2000000{\"ab\"}} + 1; int y = S.compare(P) + $bits(P) + {S, P}.len(); endmodule")
	// Base classes and interface classes that lead back to themselves through
	// typedefs, scoped names and nested classes (LRM 8.13, 8.26).
	f.Add("package p;typedef A T class A extends T::B class B extends a")
	f.Add("package p typedef A::B T class A extends T ... class B extends C")
	f.Add("typedef class B; class A extends B; int x; endclass class B extends A; endclass class C; endclass module m; A a; C c; C r; initial begin r = 1 ? a : c; a.x = 1; end endmodule")
	f.Add("typedef interface class B; interface class A extends B, B; endclass interface class B extends A, A; endclass class C implements A, B; endclass module m; C c; endmodule")
	// A call with a ref formal of a named type, bound while the claim that
	// resolves a typedef, struct, parameter or constant function holds it.
	f.Add("package p; typedef logic [7:0] byte_t; function automatic int f(ref byte_t x); return 1; endfunction logic [7:0] v; typedef logic [f(v):0] t; endpackage module m; p::t w; endmodule")
	f.Add("package p; typedef logic [7:0] byte_t; function automatic int f(ref byte_t x); return 1; endfunction logic [7:0] v; typedef struct packed { logic [f(v):0] a; } s_t; localparam int P = f(v); function automatic int g(); byte_t y; return f(y); endfunction localparam int Q = g(); endpackage module m; p::s_t s; logic [p::P + p::Q:0] w; endmodule")
	// A class that is its own base through a typedef or a qualified name (LRM 8.13).
	f.Add("package p; typedef class A; typedef A T; class A extends T; int x; function new(); super.new(); x = super.x; endfunction endclass typedef class B; class C extends p::B; endclass class B extends C; endclass endpackage module m; p::A a = new; initial a.x = 1; endmodule")
	f.Add("module m #(parameter W = 4, parameter D = W*2) (input [W-1:0] a); localparam int X = $clog2(D) + {2{W}}; logic [X:0] v = a + 1; typedef struct packed {logic [W:0] f;} s_t; s_t s; endmodule")
	f.Add("module m; function automatic int f(int n); int r = 1; for (int i = 1; i <= n; i++) r *= i; return n > 1 ? r : f(n - 1); endfunction localparam P = f(5); logic [f(3):0] v; endmodule")
	f.Add("class A; int x; function int f(int y); return x + y; endfunction endclass module m; A a; localparam P = P + 1; int q[$]; endmodule")
	f.Add("package p; typedef enum {A=1, B} e_t; localparam e_t X = B; endpackage module m; import p::*; localparam Y = X + A; endmodule")
	f.Fuzz(func(t *testing.T, src string) {
		toks, _ := preprocessor.Preprocess("f.sv", src, nil)
		file, _ := parser.Parse("f.sv", toks)
		c := NewCompilation(Options{})
		c.AddFile(file)
		m := c.Model()
		var visit func(s *Scope, depth int)
		visit = func(s *Scope, depth int) {
			if depth > 50 {
				return
			}
			for _, sym := range s.Symbols() {
				switch sym.Kind {
				case SymVariable, SymNet, SymPort, SymArg, SymParameter, SymEnumMember:
					m.TypeOf(sym)
				}
				if sym.Kind == SymParameter {
					m.ParamValue(sym, &Env{MaxSteps: 5000})
				}
				if v, ok := sym.Decl.(*ast.Variable); ok && v.InitialExpr != nil {
					ty, _ := m.TypeOf(sym)
					m.BindAssign(sym.Scope, ty, v.InitialExpr)
				}
				if sym.Child != nil {
					visit(sym.Child, depth+1)
				}
			}
		}
		for _, u := range c.Units() {
			visit(m.units[u], 0)
		}
		for _, def := range c.Definitions() {
			if s, ok := m.DefinitionScope(def); ok {
				visit(s, 0)
			}
		}
	})
}

// TypeOfIn and BindIn resolve for one instance: parameters take the values of
// the environment, and nothing leaks into the shared cache.
func TestTypesPerInstance(t *testing.T) {
	m, c := model(t, `typedef logic [3:0] fixed_t;
module top #(parameter W = 8);
  typedef logic [W-1:0] word_t;
  logic [W-1:0] v; word_t w; fixed_t f; logic [W*2-1:0] dbl;
endmodule`)
	top := defScope(t, m, c, "top")
	wsym, _ := top.Own("W")
	env := &Env{Params: map[*Symbol]Const{wsym: intConst(svint.FromInt64(32, 16))}}
	for name, want := range map[string][2]string{
		"v": {"logic [7:0]", "logic [15:0]"}, "dbl": {"logic [15:0]", "logic [31:0]"},
	} {
		def, _ := m.TypeOf(top.syms[key(name)])
		in, ds := m.TypeOfIn(top.syms[key(name)], env)
		if len(ds) != 0 || def.String() != want[0] || in.String() != want[1] {
			t.Errorf("%s: default %s, per instance %s %v; want %v", name, def, in, ds, want)
		}
	}
	// A typedef that depends on the parameter follows it too, and the default
	// answer is unchanged afterwards.
	if in, _ := m.TypeOfIn(top.syms["w"], env); in.String() != "word_t" || widthOf(in) != 16 {
		t.Errorf("w per instance: %s (%d bits)", in, widthOf(in))
	}
	if def, _ := m.TypeOf(top.syms["w"]); widthOf(def) != 8 {
		t.Errorf("w default: %d bits", widthOf(def))
	}
	if in, _ := m.TypeOfIn(top.syms["f"], env); widthOf(in) != 4 {
		t.Errorf("f: %d bits", widthOf(in))
	}
	be, ds := m.BindIn(top, parseExprText(t, "{v, v}"), env)
	if len(ds) != 0 || widthOf(be.Type()) != 32 {
		t.Errorf("BindIn width = %d %v", widthOf(be.Type()), ds)
	}
	if be, _ := m.Bind(top, parseExprText(t, "{v, v}")); widthOf(be.Type()) != 16 {
		t.Errorf("Bind (defaults) width = %d", widthOf(be.Type()))
	}
}

func TestUnboundedAndAggregateParameters(t *testing.T) {
	m, c := model(t, `typedef struct { int a; logic [7:0] b; } pair_t;
module top;
  parameter int U = $;
  parameter int K = 5;
  parameter logic [7:0] ARR [3:0] = '{1, 2, 3, 4};
  parameter int ASC [0:2] = '{10, 20, 30};
  parameter int DEF [4] = '{default: 7};
  parameter int REP [3] = '{3{9}};
  parameter pair_t P = '{a: 1, b: 8'hFF};
  parameter pair_t Q = '{2, 8'h0F};
  parameter pair_t R = '{default: 0};
  localparam X = ARR[2] + ASC[1] + DEF[3] + REP[0] + P.a + P.b + Q.a;
endmodule`)
	top := defScope(t, m, c, "top")
	eval := func(expr string) string {
		t.Helper()
		got, ds := m.Eval(top, parseExprText(t, expr), nil)
		if len(ds) != 0 {
			t.Fatalf("%s: %v", expr, ds)
		}
		return got.String()
	}
	for expr, want := range map[string]string{
		"$isunbounded(U)": "1'b1", "$isunbounded(K)": "1'b0", "$isunbounded(1)": "1'b0",
		"ARR[3]": "8'h01", "ARR[0]": "8'h04", "ASC[0]": "32'sh0000000a", "ASC[2]": "32'sh0000001e",
		"DEF[0]": "32'sh00000007", "REP[2]": "32'sh00000009",
		"P.a": "32'sh00000001", "P.b": "8'hff", "Q.a": "32'sh00000002", "Q.b": "8'h0f", "R.b": "8'h00",
		"X": "32'h00000128",
	} {
		if got := eval(expr); got != want {
			t.Errorf("%s = %s, want %s", expr, got, want)
		}
	}
	// The aggregate itself, and the errors for malformed patterns.
	if got := eval("ARR"); got != "'{8'h01, 8'h02, 8'h03, 8'h04}" {
		t.Errorf("ARR = %s", got)
	}
	if got := eval("U"); got != "$" {
		t.Errorf("U = %s", got)
	}
	bad := func(src string) []diag.Diagnostic {
		mm, cc := model(t, "module t; "+src+" endmodule")
		sc := defScope(t, mm, cc, "t")
		sym := sc.syms["BAD"]
		_, ds := mm.ParamValue(sym, nil)
		return ds
	}
	for _, src := range []string{
		"parameter int BAD [2] = '{1, 2, 3};",                       // too many items
		"parameter int BAD [3] = '{1, 2};",                          // too few, no default
		"parameter int BAD = '{1};",                                 // not an aggregate type
		"typedef struct {int a;} s_t; parameter s_t BAD = '{b: 1};", // no such member
		"parameter int BAD = $ + 1;",                                // arithmetic on $
	} {
		if ds := bad(src); len(ds) == 0 {
			t.Errorf("%s: expected a diagnostic", src)
		}
	}
}

func TestPartSelectOfAPackedArrayKeepsTheElementWidth(t *testing.T) {
	m, c := model(t, "module top; logic [7:0][3:0] v; logic [3:0] u [8]; endmodule")
	sc := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		bits int
	}{
		{"v[5 +: 4]", 16},
		{"v[7 -: 2]", 8},
		{"v[3:1]", 12},
		{"v[0 +: 1]", 4},
	} {
		be, ds := m.Bind(sc, parseExprText(t, tc.expr))
		if len(ds) != 0 {
			t.Fatalf("%s: %v", tc.expr, ds)
		}
		if w, _ := Bits(be.Type()); w != tc.bits {
			t.Errorf("%s is %d bits, want %d", tc.expr, w, tc.bits)
		}
	}
	// A slice of an unpacked array is an unpacked array of the same elements.
	be, ds := m.Bind(sc, parseExprText(t, "u[2:1]"))
	if len(ds) != 0 {
		t.Fatal(ds)
	}
	if ua, ok := Resolve(be.Type()).(*UnpackedArray); !ok || ua.Range.Size() != 2 {
		t.Errorf("u[2:1] is %v", be.Type())
	}
}

// Const.Int of a string is its integral form, up to the length its doc states.
func TestStringKeepsAShortInt(t *testing.T) {
	m, s := ctxScope(t, "")
	for _, n := range []int{1, maxKeptInt, maxKeptInt + 1, maxIntText + 1} {
		c := mustEval(t, m, s, fmt.Sprintf(`string'({%d{"a"}})`, n))
		if c.Kind != ConstString || len(c.Str) != n || c.Int.Valid() != (n <= maxKeptInt) {
			t.Errorf("%d characters: kind %v, %d characters, Int valid: %v", n, c.Kind, len(c.Str), c.Int.Valid())
		}
	}
}

// A replication of zero adds nothing to the value of a concatenation (LRM
// 11.4.12.1).
func TestZeroReplicationValue(t *testing.T) {
	m, s := ctxScope(t, "")
	c := mustEval(t, m, s, "{{0{1'b1}}, 4'h5}")
	if c.Kind != ConstInt || c.Int.Width() != 4 || c.Int.Decimal() != "5" {
		t.Fatalf("got %v (width %d)", c.Int, c.Int.Width())
	}
}

// TestVirtualInterfaceNamesAnInterface resolves "virtual name": it is a type
// only when name is an interface (LRM 25.9). Inside a parameterized class,
// checked when specialized, the interface is not looked for, as slang does.
func TestVirtualInterfaceNamesAnInterface(t *testing.T) {
	m, c := model(t, `interface ifc; logic a; endinterface
module notif; endmodule
package pk; class G #(type T = int); endclass endpackage
module top; endmodule`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		name string
		errs int
	}{{"ifc", 0}, {"notif", 1}, {"nosuch", 1}} {
		ty, ds := m.ResolveType(top, &ast.Type{Name: tc.name, Virtual: true})
		if len(ds) != tc.errs || len(ds) == 1 && ds[0].Code != diag.CodeUndeclared {
			t.Errorf("virtual %s: %v", tc.name, ds)
		}
		if _, vi := ty.(*VirtualInterface); vi != (tc.errs == 0) {
			t.Errorf("virtual %s resolves to %v", tc.name, ty)
		}
	}
	g := defScope(t, m, c, "pk").Lookup("G").Symbol.Child
	if _, ds := m.ResolveType(g, &ast.Type{Name: "nosuch", Virtual: true}); len(ds) != 0 {
		t.Errorf("in a parameterized class: %v", ds)
	}
}

// TestStdQualifiedClasses resolves the std package's classes written with
// their package, std::semaphore as semaphore (LRM 15.3, 15.4, 9.7).
func TestStdQualifiedClasses(t *testing.T) {
	m, c := model(t, `module top; endmodule`)
	top := defScope(t, m, c, "top")
	for _, name := range []string{"semaphore", "mailbox", "process", "weak_reference"} {
		ty, ds := m.ResolveType(top, &ast.Type{PackageQualifier: "std", Name: name})
		if cl, ok := ty.(*Class); len(ds) != 0 || !ok || cl.Name != name {
			t.Errorf("std::%s: %v %v", name, ty, ds)
		}
	}
	if _, ds := m.ResolveType(top, &ast.Type{PackageQualifier: "std", Name: "nosuch"}); len(ds) != 1 {
		t.Errorf("std::nosuch: %v", ds)
	}
}

// TestOpenBaseClass checks a class whose base is one of its type parameters
// (LRM 8.25): what it derives from is known only when it is specialized, so a
// handle of it, or of a class derived from it, is taken wherever a class is
// expected, as a type parameter is. A class with a known base is still held to
// it.
func TestOpenBaseClass(t *testing.T) {
	m, c := model(t, `package pk;
  class root; endclass
  class other; endclass
  class mid extends root; endclass
  virtual class wrap #(type BASE = root) extends BASE; endclass
  class item extends wrap #(mid); endclass
endpackage
module top; endmodule`)
	pk := defScope(t, m, c, "pk")
	class := func(name string) *Class {
		ty, ds := m.ResolveType(pk, &ast.Type{Name: name})
		cl, ok := ty.(*Class)
		if !ok || len(ds) != 0 {
			t.Fatalf("%s: %v %v", name, ty, ds)
		}
		return cl
	}
	if !class("wrap").OpenBase || class("mid").OpenBase {
		t.Errorf("OpenBase: wrap %v, mid %v", class("wrap").OpenBase, class("mid").OpenBase)
	}
	if got := Assignment(class("root"), class("item")); got != Assignable {
		t.Errorf("item to root: %v", got)
	}
	if got := Assignment(class("other"), class("mid")); got != Incompatible {
		t.Errorf("mid to other: %v", got)
	}
}
