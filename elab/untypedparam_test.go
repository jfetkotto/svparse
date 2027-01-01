package elab

import (
	"strings"
	"testing"
)

// A parameter declared with no type or range takes the type of its final value
// (LRM 6.20.2): after an override, the override's type, not the default's.
func TestUntypedParameterTakesOverrideType(t *testing.T) {
	for _, def := range []string{"'0", "'1", "1'b0", "0"} {
		d := mustElab(t, `
package pk; typedef enum {A, B, C, D, E, NUM} e_t; endpackage
module sub #(parameter N = `+def+`, parameter logic [N-1:0] M = '1) (input logic [N-1:0] i);
  localparam int V = N;
  localparam int B = $bits(N);
  localparam int W = $bits(i);
  localparam int MB = $bits(M);
  localparam int D = N - 1;
endmodule
module top;
  sub #(.N(5)) a (.i(5'd0));
  sub #(.N(3'd5)) b (.i(5'd0));
  sub #(.N(pk::NUM)) c (.i(5'd0));
  sub #(5, 5'd3) e (.i(5'd0));
endmodule`, Options{Tops: []string{"top"}})
		for path, bits := range map[string]string{"a": "32'sh00000020", "b": "32'sh00000003", "c": "32'sh00000020", "e": "32'sh00000020"} {
			n := d.Find("top." + path)
			for name, want := range map[string]string{"V": "32'sh00000005", "B": bits, "W": "32'sh00000005", "MB": "32'sh00000005", "D": "32'sh00000004"} {
				if got := paramStr(n, name); got != want {
					t.Errorf("default %s, %s: %s = %s, want %s", def, path, name, got, want)
				}
			}
		}
	}
}

// Without an override the default gives the type, and a typed parameter
// converts what it is given.
func TestUntypedParameterWithoutOverride(t *testing.T) {
	d := mustElab(t, `
module sub #(parameter N = '0, parameter int T = '0, parameter R = 1) ();
  localparam int B = $bits(N);
  localparam int TB = $bits(T);
  localparam real H = R / 2;
  localparam int OK = H == 1.25;
endmodule
module top;
  sub #(.T(3'd5), .R(2.5)) u ();
endmodule`, Options{Tops: []string{"top"}})
	n := d.Find("top.u")
	for name, want := range map[string]string{"B": "32'sh00000020", "TB": "32'sh00000020", "OK": "32'sh00000001"} {
		if got := paramStr(n, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}

// The override of an untyped parameter makes it a logic vector, not the
// override's enum or struct type, and "signed" holds whatever it is given (LRM
// 6.20.2).
func TestUntypedParameterIsAVector(t *testing.T) {
	const prelude = `
typedef struct packed { logic [3:0] a; } s_t;
module str #(parameter s_t N = s_t'(0)) (); localparam int V = N.a; endmodule
module sgn #(parameter signed N = '0, parameter unsigned U = 0) ();
  localparam bit NEG = N < 0;
  localparam bit POS = U > 0;
  localparam int B = $bits(N);
endmodule
`
	for _, tc := range []struct{ def, args string }{
		{"0", "#(.N(P))"},
		{"s_t'(0)", ""},
		{"s_t'(0)", "#(.N(P))"},
	} {
		_, ds := elaborate(t, prelude+`
module vec #(parameter N = `+tc.def+`) (); localparam int V = N.a; endmodule
module top;
  localparam s_t P = 4'h5;
  vec `+tc.args+` u ();
endmodule`, Options{Tops: []string{"top"}})
		if len(ds) != 1 || !strings.Contains(ds[0].Message, "only a constant struct has members") {
			t.Errorf("default %s, arguments %q: expected missing member a, got %v", tc.def, tc.args, ds)
		}
	}
	d := mustElab(t, prelude+`
module top;
  localparam s_t P = 4'h5;
  str #(.N(P)) s ();
  sgn #(.N(4'd15), .U(-1)) g ();
  sgn h ();
endmodule`, Options{Tops: []string{"top"}})
	if got := paramStr(d.Find("top.s"), "V"); got != "32'sh00000005" {
		t.Errorf("V = %s, want 5", got)
	}
	g := d.Find("top.g")
	for name, want := range map[string]string{"NEG": "1'b1", "POS": "1'b1", "B": "32'sh00000004", "N": "4'shf"} {
		if got := paramStr(g, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}

// The final value controls the implied range, whether supplied by a default,
// instance assignment or defparam (LRM 6.20.2, 6.20.4, 5.7.1).
func TestUnbasedUnsizedParameter(t *testing.T) {
	d := mustElab(t, `
class C #(parameter P = '1, parameter signed S = ('1));
  localparam int W = $bits(P);
endclass
module child #(parameter P = 1'b0, parameter signed S = 1'b0,
               parameter Q = '1, parameter [4:0] R = '0, parameter bit T = 0);
  localparam int W = $bits(P);
endmodule
module top;
  child #((('1)), '1, 1'b1, '1, 'x) a();
  child b();
  defparam b.P = '1, b.S = ('1), b.Q = 1'b1, b.R = '1, b.T = 'x;
  localparam A = C#()::P, B = C#()::S, W = C#()::W;
  localparam X = C#(('x))::P, Z = C#('z)::P;
  localparam N = C#(1'b1)::W, V = C#('0, '1)::S;
endmodule`, Options{Tops: []string{"top"}})
	for _, path := range []string{"top.a", "top.b"} {
		n := d.Find(path)
		for name, want := range map[string]string{
			"P": "32'hffffffff", "S": "32'shffffffff", "W": "32'sh00000020",
			"Q": "1'b1", "R": "5'b11111", "T": "1'b0",
		} {
			if got := paramStr(n, name); got != want {
				t.Errorf("%s.%s = %s, want %s", path, name, got, want)
			}
		}
	}
	for name, want := range map[string]string{
		"A": "32'hffffffff", "B": "32'shffffffff", "W": "32'sh00000020",
		"X": "32'bxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", "Z": "32'bzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz", "N": "32'sh00000001", "V": "32'shffffffff",
	} {
		if got := paramStr(d.Find("top"), name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}
