package sema

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

type each func(ast.Node)

func (f each) Visit(n ast.Node) ast.Visitor {
	if n != nil {
		f(n)
	}
	return f
}

func FuzzQuery(f *testing.F) {
	// Enums whose values are made of earlier members.
	f.Add("module m #(int n = 5); typedef enum {A = n, B = A * 2, C = f(B), D = B | C, E} t; function automatic int f(int i); t v = B; return v + i; endfunction t x; localparam t k = E; int w[$]; initial w = w.find with (item > $bits(enum {item = A, F = item * 3})); let l(int a) = $bits(enum {a = 2, G = a + E}); if (k == 3) begin : g enum logic [k:0] {H = ~A, I = f(I)} y; end class c #(int n = 1); extern function int g(); extern constraint z; rand int r; endclass function int c::g(); enum {J = n, K = J * 3} v; return K; endfunction constraint c::z { r > $bits(enum {L = n, M = 1}); } c #(2) o; endmodule")
	// Enums whose values read names of what is around them.
	f.Add("module m; localparam int A = 3; int w[$]; if (1) begin : g typedef enum {A = A + 1, B = A} t; end initial w = w.find with (item > w.sum(k) with (k + item.index + $bits(enum {C = $bits(item), D = D}))); let f(a, byte b) = $bits(enum {E = $bits(a), F = $bits(b)}); class c #(int n = 1, type T = enum {G = n, H = 1}); rand int x; constraint l { foreach (w[i]) x > $bits(enum {I = $bits(i)}); } endclass c #(2, int) o; initial randsequence (s) s : t(1); t(int p) : { int q; q = $bits(enum {J = $bits(p), K = $bits(q)}); }; endsequence endmodule")
	// Enums whose values and bases each instance and specialization decides.
	f.Add("module s #(int n = 5, enum logic [n:0] {A = n, B = 1} p = B, type T = C#(enum {D = n, E = 1})) (input enum {F = n, G = 1} q); typedef enum logic [1:0] {H = n, I = 1} t [2]; t v; localparam int k = I + D; if (n > 1) begin : g typedef enum {J = n, K = 1} u; end checker c; enum {L = n, M = 1} w; endchecker endmodule class C #(type T = enum {A, B}, int n = 1, enum {D = n, E} k = type(k)'(n), type U = enum {P = n, Q = 1}); T x; localparam int i = U'(k); endclass module m; s #(1) a(.q()); s #(.n(2), .T(int)) b(.q()); C#(.n(1), .U(int)) c; int i = C#(.n(1), .U(int))::Q; for (genvar g = 0; g < 2; g++) begin : l typedef enum {A = g, B = 1} t; end endmodule")
	// Enums written in headers, whose names the scope around them has (LRM 6.19).
	f.Add("module s #(int W = 4, type T = enum logic [W-1:0] {A = W, B}, enum {C, D = B} p = D) (input enum {E = 2 * W, F} q, input struct packed {enum logic {G, H} e;} r); localparam type U = enum {I = F}; for (genvar i = 0; i < $bits(enum {J = i, K}); i += 32) begin : g localparam int x = J + W; end function automatic enum {L = W} f(enum {M, N} a = N); for (enum {O, P} v = O; v != P; v = P) begin int k = $bits(enum {Q = $bits(v)}) + Q; end return L; endfunction localparam int y = f() + B + F + I; endmodule class c #(type T = enum {A, B}, int n = B); rand T x; constraint k { x < $bits(enum {C = $bits(x)}) + C; } endclass module m; s u(.q(), .r()); s #(1, int) v(.q(), .r()); c #(byte) h; endmodule")
	// Enums of bases of more than one word, counted over its end (LRM 6.19).
	f.Add("module m #(int n = 5); enum longint {A = '1, B, C = 0} a; enum logic [64+n:0] {D[3] = '1, E, F = 'x, G = 'x, H} b; enum bit signed [199:0] {I = 1 << 64 - 1, J[2], K = -1, L = '1} c; enum {Y0 = Y1, Y1 = 3, Y2 = Y0} d; endmodule")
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
	f.Add("module m; typedef struct packed {logic [3:0] a;} s_t; s_t s = '{default: 1}; int q[$]; initial q = q.find(it) with (it.index > top.u.x + s.a); endmodule")
	f.Add("class c; c next; int v; endclass module m; c h; localparam P = P + 1; initial h.next.v += $bits(nope_t) + a.b.c; endmodule")
	f.Fuzz(func(t *testing.T, src string) {
		toks, _ := preprocessor.Preprocess("f.sv", src, nil)
		file, _ := parser.Parse("f.sv", toks)
		c := NewCompilation(Options{})
		c.AddFile(file)
		m := c.Model()
		in := m.NewInstance(nil)
		budget := 2000
		for _, d := range file.Decls {
			s, ok := m.ScopeOf(d)
			if !ok {
				continue
			}
			ast.Walk(each(func(n ast.Node) {
				if e, ok := n.(ast.Expr); ok && budget > 0 {
					budget--
					be, _ := m.Query(s, e)
					m.QueryAssign(s, be.Type(), e)
					m.QueryAssign(s, nil, e)
					in.Query(s, e)
				}
			}), d)
		}
	})
}
