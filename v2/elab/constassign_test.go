package elab

import "testing"

// A streaming concatenation is a constant when its operands are (LRM 11.4.14),
// and a narrower signed value assigned to an unsigned parameter is extended
// with its sign (LRM 10.7).
func TestConstantStreamingAndSignExtension(t *testing.T) {
	mustElab(t, `module m;
  localparam logic [7:0] A = 8'b1100_0001;
  localparam logic [7:0] R = {<< {A}};
  localparam logic [7:0] N = {<< 4 {A}};
  localparam logic [5:0] P = {<< 4 {6'b11_0101}};
  localparam logic [15:0] B = {<< byte {16'hABCD}};
  localparam logic [7:0] S = {>> 4 {A}};
  if (R !== 8'b1000_0011) $error("reverse");
  if (N !== 8'b0001_1100) $error("nibbles");
  if (P !== 6'b0101_11) $error("short last slice");
  if (B !== 16'hCDAB) $error("bytes");
  if (S !== A) $error("left to right");
  localparam logic [7:0] C = 4'sb1111;
  localparam logic signed [3:0] SN = 4'sb1111;
  localparam logic [7:0] C3 = SN;
  localparam logic [7:0] U = 4'b1111;
  if (C !== 8'hFF || C3 !== 8'hFF) $error("sign extension");
  if (U !== 8'h0F) $error("zero extension");
endmodule`, Options{})
}

// "struct packed signed" makes the whole vector signed (LRM 7.2.1).
func TestSignedPackedStructIsSigned(t *testing.T) {
	mustElab(t, `module m;
  typedef struct packed signed { logic [3:0] a; logic [3:0] b; } s_t;
  typedef struct packed { logic [3:0] a; logic [3:0] b; } u_t;
  localparam s_t S = 8'hFF;
  localparam u_t U = 8'hFF;
  localparam int I = S;
  if (S != -1 || I != -1) $error("signed");
  if (U != 255) $error("unsigned");
endmodule`, Options{})
}

// A member key beats a type key, which beats default (LRM 10.9.2).
func TestPatternTypeKeys(t *testing.T) {
	mustElab(t, `module m;
  typedef struct { int a; byte b; int c; } s_t;
  localparam s_t S3 = '{a: 1, int: 2, default: 3};
  localparam s_t S4 = '{int: 2, byte: 5, default: 3};
  if (S3.a != 1 || S3.c != 2 || S3.b != 3) $error("member, type, default");
  if (S4.a != 2 || S4.b != 5 || S4.c != 2) $error("type keys");
endmodule`, Options{})
}

// Built-in array methods are checked against the element type (LRM 7.10.2,
// 7.12.3), wherever the expression is checked from.
func TestArrayMethodElementTypes(t *testing.T) {
	for src, want := range map[string]bool{
		"module m; string q [$]; struct { int a; } s; initial q.push_back(s); endmodule":   true,
		"module m; string s [] = '{\"a\"}; string r; initial r = s.sum(); endmodule":       true,
		"module m; int q [$]; initial begin q.push_back(1); q.insert(0, 2); end endmodule": false,
		"module m; int s [] = '{1}; int r; initial r = s.sum(); endmodule":                 false,
	} {
		_, ds := elaborate(t, src, Options{CheckAssignments: true})
		if got := len(ds) > 0; got != want {
			t.Errorf("%s: diagnostics %v, want error: %v", src, ds, want)
		}
	}
}

// A parameter takes a value and a type parameter a type (LRM 6.20.3).
func TestParameterKindOverrides(t *testing.T) {
	for src, want := range map[string]bool{
		"module c #(parameter type T = int) (); endmodule module m; c #(.T(5 + 5)) u (); endmodule": true,
		"module c #(parameter int P = 1) (); endmodule module m; c #(.P(int)) u (); endmodule":      true,
		"module c #(parameter type T = int) (); endmodule module m; c #(.T(logic)) u (); endmodule": false,
		"module c #(parameter int P = 1) (); endmodule module m; c #(.P(3)) u (); endmodule":        false,
	} {
		_, ds := elaborate(t, src, Options{})
		if got := len(ds) > 0; got != want {
			t.Errorf("%s: diagnostics %v, want error: %v", src, ds, want)
		}
	}
}
