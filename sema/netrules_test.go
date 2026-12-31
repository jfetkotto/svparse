package sema

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// Declaration rules of LRM chapter 6: nets, const, chandle, nettype, $cast.
func TestDeclarationRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"real net", "module m; wire real w; endmodule", "invalid-type"},
		{"two-state net", "module m; wire int w; endmodule", "invalid-type"},
		{"four-state net", "module m; wire logic [3:0] w; wire [1:0] v; endmodule", ""},
		{"net of an unpacked struct and union", "module m; typedef struct { logic a; integer b; } s_t; typedef union { logic [3:0] x; logic [1:0] y; } u_t; wire s_t s; tri u_t u; endmodule", ""},
		{"net of nested unpacked aggregates", "module m; typedef struct { logic a; } s_t; typedef logic a_t [2]; typedef struct { s_t s [2]; a_t a; struct packed { logic x; bit y; } p; } n_t; typedef n_t l_t [3]; wire n_t n; wire l_t l [2]; wire struct { n_t x; n_t y; } w; endmodule", ""},
		{"net of a struct with a 2-state member", "module m; typedef struct { logic a; int i; } s_t; wire s_t w; endmodule", "invalid-type"},
		{"net of a struct with a real", "module m; typedef struct { logic a; real r; } s_t; wire s_t w; endmodule", "invalid-type"},
		{"net of a struct with a string", "module m; typedef struct { logic a; string s; } s_t; wire s_t w; endmodule", "invalid-type"},
		{"net of a union with a 2-state member", "module m; typedef union { logic x; bit y; } u_t; wire u_t w; endmodule", "invalid-type"},
		{"net of a struct holding an invalid struct", "module m; typedef struct { int i; } s_t; typedef struct { logic a; s_t s [2]; } n_t; wire n_t w; endmodule", "invalid-type"},
		{"net of a struct holding a queue", "module m; typedef struct { logic q [$]; } s_t; wire s_t w; endmodule", "invalid-type"},
		{"net of a tagged union with a void member", "module m; typedef union tagged { void v; logic a; } u_t; wire u_t w; endmodule", "invalid-type"},
		{"net of an enum of a named logic with a dimension", "module m; typedef logic b_t; typedef enum b_t [1:0] {E} i_t; wire i_t i; wire vectored i_t v; endmodule", ""},
		{"net of an enum of a named bit with a dimension", "module m; typedef bit b_t; typedef enum b_t [1:0] {E} i_t; wire i_t i; endmodule", "invalid-type"},
		{"net of an unpacked array of bit", "module m; typedef bit a_t [2]; wire a_t w; endmodule", "invalid-type"},
		{"net of a dynamic array", "module m; typedef logic a_t []; wire a_t w; endmodule", "invalid-type"},
		{"net arrays of a fixed size", "module m; localparam N = 2; typedef struct { logic a; } s_t; wire w [N]; wire logic [1:0] v [1:0][3]; wire s_t s [N]; endmodule", ""},
		{"dynamic array of nets", "module m; wire logic w []; endmodule", "invalid-type"},
		{"queue of nets of implicit type", "module m; wire w [$]; wire [1:0] v [$:3]; endmodule", "invalid-type,invalid-type"},
		{"associative array of nets", "module m; wire logic v [int]; tri logic u [*]; endmodule", "invalid-type,invalid-type"},
		{"queue of an unpacked struct net", "module m; typedef struct { logic a; } s_t; wire s_t w [$]; endmodule", "invalid-type"},
		{"associative array of an unpacked struct net", "module m; typedef struct { logic a; } s_t; wire s_t w [int]; endmodule", "invalid-type"},
		{"dynamic array of an unpacked array net", "module m; typedef logic a_t [2]; wire a_t w []; endmodule", "invalid-type"},
		{"queue inside a fixed array of nets", "module m; wire logic w [2][$]; endmodule", "invalid-type"},
		{"queue of nets of a type parameter", "module m #(parameter type T = logic); wire T w [$]; endmodule", "invalid-type"},
		{"vectored or scalared with a packed dimension", "module m; typedef logic [1:0] v_t; typedef v_t a_t [2]; wire vectored [0:0] a; wire scalared logic [3:0] b [2]; wire vectored v_t c; wire scalared a_t d; endmodule", ""},
		{"vectored or scalared where the type may imply a dimension", "module m #(parameter type T = logic); typedef struct packed { logic a; } p_t; typedef union packed { logic a; } u_t; typedef enum integer { B } f_t; typedef enum logic [0:0] { C } g_t; typedef logic [1:0] v_t; typedef enum v_t { D } h_t; wire vectored p_t a; wire vectored u_t u; wire scalared integer b; wire vectored f_t f; wire vectored g_t g; wire vectored h_t h; wire vectored T d; endmodule", ""},
		{"vectored or scalared scalar", "module m; wire vectored a; wire scalared logic b; wire vectored signed c; trireg (small) vectored d; endmodule", "invalid-type,invalid-type,invalid-type,invalid-type"},
		{"vectored or scalared unpacked array", "module m; wire vectored a [3:0]; wire scalared logic b [1:0]; endmodule", "invalid-type,invalid-type"},
		{"vectored or scalared of a scalar typedef", "module m; typedef logic b_t; typedef b_t a_t [2]; wire vectored b_t a; wire scalared a_t b; endmodule", "invalid-type,invalid-type"},
		{"vectored or scalared unpacked struct and union", "module m; typedef struct { logic [3:0] a; } s_t; typedef union { logic [3:0] a; } u_t; wire vectored s_t a; wire scalared u_t b; endmodule", "invalid-type,invalid-type"},
		{"vectored or scalared enum of a scalar", "module m; typedef enum logic { A } e_t; typedef logic b_t; typedef enum b_t { B } f_t; typedef enum reg { C } g_t; typedef e_t a_t [2]; wire vectored e_t a; wire scalared f_t b; wire vectored g_t c [2]; wire scalared a_t d; wire vectored enum logic { D } e; endmodule", "invalid-type,invalid-type,invalid-type,invalid-type,invalid-type"},
		{"net of a tagged union of 4-state members", "module m; typedef union tagged { logic a; logic [3:0] b; } u_t; typedef union tagged packed { logic a; logic [3:0] b; } p_t; wire u_t u; wire u_t v [2]; wire p_t p; endmodule", ""},
		{"net of aggregates of a type parameter", "module m #(parameter type T = logic); typedef struct { T a; } s_t; typedef union { T a; logic b; } u_t; typedef T arr_t [2]; typedef struct { s_t s [2]; arr_t a; } n_t; wire s_t s; wire u_t u; wire arr_t a; wire n_t n; endmodule", ""},
		{"net of a packed array or struct of a type parameter", "module m #(parameter type T = logic); wire T [1:0] a; typedef struct packed { T a; } p_t; typedef T [3:0] v_t; typedef union packed { T [1:0] a; logic [1:0] b; } u_t; typedef struct packed { T [1:0] a; bit b; } m_t; wire p_t p; wire v_t [1:0] v; wire u_t u; wire m_t x; wire p_t y [2]; endmodule", ""},
		{"net of a packed type with no type parameter in it", "module m #(parameter type T = logic); typedef struct packed { bit a; } b_t; typedef struct packed { bit [1:0] a; bit b; } c_t; wire b_t [1:0] a; wire c_t c; wire bit [1:0] d; endmodule", "invalid-type,invalid-type,invalid-type"},
		{"net of a packed type on a type parameter that cannot be overridden", "module h; localparam type L = bit; wire L [1:0] a; typedef struct packed { L x; } s_t; wire s_t c; endmodule module i #(parameter int N = 1); parameter type P = bit; wire P [1:0] a; endmodule package pk; localparam type Q = bit; endpackage module j; wire pk::Q [1:0] a; endmodule", "invalid-type,invalid-type,invalid-type,invalid-type"},
		{"net of a packed type on a type parameter of a module without a port list", "module m; parameter type P = bit; wire P [1:0] a; endmodule module n #(parameter type T = bit); wire T [1:0] a; endmodule", ""},
		{"net of a type parameter that is its declared type", "module m; localparam type L = logic; wire L [1:0] a; wire L b; typedef struct packed { L x; } s_t; wire s_t c; typedef struct { L q; } u_t; wire u_t d; wire L e [2]; endmodule package pk; localparam type R = logic; endpackage module n; wire pk::R [1:0] a; endmodule", ""},
		{"net of a localparam type that is 2-state", "module m; localparam type L = bit; wire L [1:0] a; wire L b; typedef struct { L q; } u_t; wire u_t d; wire L e [2]; endmodule", "invalid-type,invalid-type,invalid-type,invalid-type"},
		{"net of a 2-state type parameter in a generate block or under an empty port list", "module m; if (1) begin : g parameter type G = bit; wire G [1:0] w; end endmodule module n #(); parameter type P = bit; wire P [1:0] a; endmodule module o #(parameter int N = 1); parameter type P = bit; wire P [1:0] a; endmodule", "invalid-type,invalid-type,invalid-type"},
		{"net of a localparam type on an overridable one", "module m #(parameter type T = bit); localparam type L = T; wire L [1:0] a; wire L b; typedef struct packed { L x; } s_t; wire s_t c; endmodule", ""},
		{"net of an enum on a type parameter", "module m #(parameter type T = logic); typedef enum T {A, B} e_t; wire e_t w; typedef struct packed { e_t x; } s_t; wire s_t s; endmodule", ""},
		{"enum on a class body type parameter is its declared type", "class C; parameter type P = real; typedef enum P {A, B} e_t; endclass class D; parameter type Q = logic; typedef enum Q {A, B} e_t; endclass", "invalid-enum-value"},
		{"local type parameters that name themselves do not loop", "module m; localparam type C = C; typedef struct packed { C q; } s_t; s_t s; wire C w; localparam type A = B; localparam type B = A; typedef struct packed { A q; } t_t; t_t t; wire A x; endmodule package p; parameter type D = D; typedef struct packed { D q; } s_t; endpackage module n; p::s_t s; wire p::D w; endmodule", "invalid-type,invalid-type,invalid-type,invalid-type"},
		{"local type parameter holding itself in a struct does not overflow the stack", "package p; localparam type S = struct packed { S q; logic r; }; function bit f(S a, S b); return a == b; endfunction S x, y; function bit g(); return x == y; endfunction endpackage", "invalid-type"},
		{"type parameter with a dimension names itself", "module m; localparam type A = A [1:0]; endmodule", "invalid-type"},
		{"type parameters with dimensions in a cycle", "module m; localparam type A = B [1:0]; localparam type B = A; endmodule", "invalid-type,invalid-type"},
		{"local type parameter holding itself in a nested struct", "module m; localparam type S = struct packed { struct packed { S x; } y; }; wire S w; endmodule package p; localparam type S = struct packed { struct packed { S x; } y; }; endpackage module n; wire p::S w; endmodule", "invalid-type,invalid-type"},
		{"type parameter naming an enum A does not follow with more errors", "module m; localparam type A = A [1:0]; typedef enum A {X} e_t; endmodule", "invalid-type"},
		{"type parameter used before its declaration", "module m; localparam type D = E; localparam type E = logic; endmodule", "invalid-type"},
		{"two packed dimensions on a type default keep their order", "module m #(parameter int N = 4, parameter type T = logic); localparam type Q = T [1:0][N-1:0]; if ($left(Q) != 1) begin : g1 end endmodule", ""},
		{"type parameter default with a packed dimension", "typedef bit b_t; module m; localparam type L = b_t [1:0]; wire L w; endmodule", "invalid-type"},
		{"cyclic type parameter default is reported", "module m; localparam type A = B; localparam type B = A; endmodule", "invalid-type,invalid-type"},
		{"type parameter chain is not a cycle", "module m; localparam type E = logic; localparam type D = E; localparam type F = D; wire F w; endmodule", ""},
		{"enum on a type parameter with a dimension", "module m #(parameter type T = logic); typedef enum T [3:0] {A, B} e_t; e_t e; endmodule", ""},
		{"enum on a typedef of a type parameter with a dimension", "module m #(parameter type T = logic); typedef T [3:0] v_t; typedef enum v_t {A, B} e_t; e_t e; endmodule", ""},
		{"enum on a function type parameter", "module m; function automatic int f(); parameter type P = real; typedef enum P {A, B} e_t; e_t e; return 0; endfunction endmodule", "invalid-enum-value"},
		{"net port of a 2-state type", "module m (input wire bit [1:0] a, output wire int b, input wire logic [1:0] ok, input bit c); endmodule", "invalid-type,invalid-type"},
		{"net of an enum on a 2-state base", "module m; typedef enum bit {A, B} e_t; wire e_t w; endmodule", "invalid-type"},
		// A known limitation, not the rule: the override makes these nets illegal
		// (LRM 6.7.1) and slang reports them, but net types are not checked per
		// instance.
		{"known limitation: 2-state override of a net's type parameter is not checked", "module c #(parameter type T = logic); typedef struct { T a; } s_t; typedef T arr_t [2]; wire s_t s; wire arr_t a; wire T w; endmodule module m; c #(.T(int)) u (); endmodule", ""},
		{"net of a struct with a type parameter and a 2-state member", "module m #(parameter type T = logic); typedef struct { T a; int i; } s_t; wire s_t w; endmodule", "invalid-type"},
		{"net of a struct with an unknown member type", "module m; typedef struct { nope_t a; } s_t; wire s_t w; endmodule", "undeclared-identifier"},
		{"net of an array of an unknown type", "module m; typedef nope_t arr_t [2]; wire arr_t w; endmodule", "undeclared-identifier"},
		{"charge strength on a wire", "module m; wire (large) w; endmodule", "invalid-type"},
		{"charge strength on a trireg", "module m; trireg (large) w; endmodule", ""},
		{"highz both", "module m; logic a; wire (highz0, highz1) w = a; endmodule", "invalid-type"},
		{"same value strengths", "module m; logic a; wire (strong1, weak1) w = a; endmodule", "invalid-type"},
		{"good strengths", "module m; logic a; wire (strong0, weak1) w = a; wire (highz0, strong1) v = a; endmodule", ""},
		{"const assigned", "module m; const int C = 5; initial C = 6; endmodule", "assign-to-constant"},
		{"const without a value", "module m; const int C; endmodule", "invalid-type"},
		{"chandle driven", "module m; chandle h; assign h = null; endmodule", "invalid-lvalue"},
		{"nettype of string", "module m; nettype string snet; endmodule", "invalid-type"},
		{"nettype of real", "module m; nettype real rnet; endmodule", ""},
		{"nettype of a 4-state integral type", "module m; nettype logic [3:0] n1; nettype integer n2; nettype time n3; endmodule", ""},
		{"nettype of 2-state integral types", "module m; nettype bit n1; nettype int n2; nettype byte n3; nettype shortint n4; nettype longint n5; nettype bit [3:0] n6; endmodule", ""},
		{"nettype of an enum", "module m; typedef enum { A, B } e_t; typedef enum logic [1:0] { C, D } f_t; nettype e_t n1; nettype f_t n2; endmodule", ""},
		{"nettype of a packed union of 2-state members", "module m; typedef union packed { bit [1:0] a; bit [1:0] b; } u_t; nettype u_t n; endmodule", ""},
		{"nettype of an unpacked array of int", "module m; typedef int a_t [2]; nettype a_t n; endmodule", ""},
		{"nettype of an unpacked struct and union of valid members", "module m; typedef struct { int i; real r; } s_t; typedef union { int i; real r; } u_t; nettype s_t n1; nettype u_t n2; endmodule", ""},
		{"nettype of a struct with a string", "module m; typedef struct { int i; string s; } s_t; nettype s_t n; endmodule", "invalid-type"},
		{"nettype of a union with an event", "module m; typedef union { int i; event e; } u_t; nettype u_t n; endmodule", "invalid-type"},
		{"nettype of a struct holding a struct with a queue", "module m; typedef struct { struct { int q [$]; } inner; } s_t; nettype s_t n; endmodule", "invalid-type"},
		{"nettype of a dynamic array", "module m; typedef int d_t []; nettype d_t n; endmodule", "invalid-type"},
		{"nettype of an associative array", "module m; typedef int a_t [string]; nettype a_t n; endmodule", "invalid-type"},
		{"nettype of chandle and event", "module m; nettype chandle n1; nettype event n2; endmodule", "invalid-type,invalid-type"},
		{"real bitwise", "module m; real a, b, c; initial c = a & b; endmodule", "invalid-expression"},
		{"real modulus", "module m; real a, b, c; initial c = a % b; endmodule", "invalid-expression"},
		{"real arithmetic", "module m; real a, b, c; initial c = a * b + a / b; endmodule", ""},
		{"$cast to a constant", "module m; typedef enum { A, B } e_t; initial void'($cast(A, 1)); endmodule", "invalid-expression"},
		{"$cast with one argument", "module m; int i; initial void'($cast(i)); endmodule", "argument-count"},
	}
	for _, c := range cases {
		got := codes(checkSrc(t, c.src))
		if ds := checkNames(t, c.src); len(ds) > 0 {
			if got != "" {
				got += ","
			}
			got += codes(ds)
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// A dimension still being typed is a syntax error and nothing else; a finished
// one beside it is still checked.
func TestIncompleteNetDimension(t *testing.T) {
	for _, c := range []struct{ name, decl, want string }{
		{"size", "wire logic w [\n logic x;", ""},
		{"queue", "wire w [$\n logic x;", ""},
		{"queue bound", "wire logic w [$:\n logic x;", ""},
		{"queue bound left out", "wire w [$:];", ""},
		{"index type", "wire w [int\n logic x;", ""},
		{"second dimension", "wire w [2][\n logic x;", ""},
		{"range", "wire w [1:\n logic x;", ""},
		{"finished queue before an unfinished dimension", "wire w [$][\n logic x;", "invalid-type"},
	} {
		toks, _ := preprocessor.Preprocess("t.sv", "module m;\n  "+c.decl+"\nendmodule", nil)
		file, errs := parser.Parse("t.sv", toks)
		if len(errs) == 0 {
			t.Errorf("%s: no syntax error", c.name)
		}
		comp := NewCompilation(Options{})
		comp.AddFile(file)
		m := comp.Model()
		if got := codes(append(m.CheckStatements(), m.CheckNames()...)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// LRM 6.3.2 requires a continuous assignment in the declaration of each net.
func TestNetDriveStrengthAssignment(t *testing.T) {
	ds := checkNames(t, `module m;
  wire (strong1,strong0) reg b = 1;
  trireg (small) cap;
  wire x, y;
  assign (strong0, strong1) x = b;
  buf (strong0, strong1) (y, b);
  wire (strong0, strong1) logic #1
    first,
    middle = b,
    last;
  assign last = 0;
endmodule`)
	if codes(ds) != "invalid-type,invalid-type" || ds[0].Range.Line != 7 || ds[1].Range.Line != 9 ||
		ds[0].Clause != "6.3.2" || ds[1].Clause != "6.3.2" {
		t.Errorf("expected 6.3.2 errors only on first and last, got %+v", ds)
	}
}

func TestNetDriveStrengthBrokenAssignment(t *testing.T) {
	for _, rhs := range []string{"", "1 +"} {
		toks, _ := preprocessor.Preprocess("t.sv", "module m; wire (strong0, strong1) a = "+rhs+", b = 0; endmodule", nil)
		file, errs := parser.Parse("t.sv", toks)
		if len(errs) == 0 {
			t.Errorf("%q: missing syntax error", rhs)
		}
		comp := NewCompilation(Options{})
		comp.AddFile(file)
		if ds := comp.Model().CheckNames(); len(ds) != 0 {
			t.Errorf("%q: unexpected diagnostics: %+v", rhs, ds)
		}
	}
}

// Only a drive strength pair can require an assignment (LRM A.2.2.2, 6.3.2).
func TestNetStrengthChargeInPair(t *testing.T) {
	for _, pair := range []string{"small,large", "medium,strong1", "strong0,small"} {
		for _, rhs := range []string{"", " = i"} {
			src := "module m(input i); wire (" + pair + ") x" + rhs + "; endmodule"
			if ds := checkNames(t, src); len(ds) != 1 || ds[0].Clause != "A.2.2.2" {
				t.Errorf("%s: expected one strength error, got %+v", src, ds)
			}
		}
	}
}
