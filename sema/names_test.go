package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

func checkNames(t *testing.T, src string) []diag.Diagnostic {
	t.Helper()
	toks, _ := preprocessor.Preprocess("n.sv", src, nil)
	file, errs := parser.Parse("n.sv", toks)
	if len(errs) != 0 {
		t.Fatalf("parse errors: %v", errs)
	}
	c := NewCompilation(Options{})
	c.AddFile(file)
	return c.Model().CheckNames()
}

func TestCheckNamesReportsUndeclaredNames(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"continuous rhs", "module m(output b); assign b = nosuch; endmodule", "nosuch"},
		{"procedural rhs", "module m; logic [3:0] x; always_comb x = nosuch + 1; endmodule", "nosuch"},
		{"condition", "module m; logic x; always_comb if (nosuch) x = 1; else x = 0; endmodule", "nosuch"},
		{"index", "module m; logic [3:0] x; logic y; assign y = x[nosuch]; endmodule", "nosuch"},
		{"range", "module m; logic [nosuch:0] x; endmodule", "nosuch"},
		// A declared type is resolved without its packed ranges, whose names
		// the walk binds: each is still reported, and once.
		{"range of a named type", "package p; typedef logic t_t; endpackage module m; p::t_t [nosuch:0] x; endmodule", "nosuch"},
		{"second range", "module m; logic [3:0][nosuch:0] x; endmodule", "nosuch"},
		{"package name in a range", "package p; endpackage module m; logic [p::nosuch:0] x; endmodule", "nosuch"},
		{"type in a range", "module m; logic [$bits(nosuch)-1:0] x; endmodule", "nosuch"},
		{"argument range", "module m; function void f(logic [nosuch:0] a); endfunction endmodule", "nosuch"},
		{"enum base range", "module m; typedef enum logic [nosuch:0] {A} e_t; endmodule", "nosuch"},
		{"unknown type with a range", "module m; nosuch_t [3:0] x; endmodule", "nosuch_t"},
		{"initialiser", "module m; logic x = nosuch; endmodule", "nosuch"},
		{"port connection expression", "module m(input a); leaf u(.p(a & nosuch[0])); endmodule module leaf(input p); endmodule", "nosuch"},
		{"parameter override", "module m; leaf #(.W(nosuch)) u(); endmodule module leaf #(parameter W = 1)(); endmodule", "nosuch"},
		{"function call", "package p; int x = nosuch(1); endpackage", "nosuch"},
		{"in a function", "module m; function int f(int a); return a + nosuch; endfunction endmodule", "nosuch"},
		{"generate condition", "module m; if (nosuch) begin : g end endmodule", "nosuch"},
		{"package", "package p; localparam int X = nosuch; endpackage", "nosuch"},
		{"pattern variable in the false branch", "module m; typedef union tagged { int I; void N; } u_t; u_t u; int r; initial r = u matches tagged I .n ? 1 : n; endmodule", "n"},
		{"after a use before declaration of a different name", "module m(output b); assign b = later; logic other; endmodule", "later"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ds := checkNames(t, tc.src)
			if len(ds) != 1 || ds[0].Code != diag.CodeUndeclared || !strings.Contains(ds[0].Message, tc.want) {
				t.Fatalf("got %v", ds)
			}
		})
	}
}

func TestCheckNamesAcceptsDeclaredAndImplicitNames(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"ports and locals", "module m(input [3:0] a, output logic [3:0] b); logic [3:0] t; always_comb begin t = a; b = t + 1; end endmodule"},
		{"parameters in ranges", "module m #(parameter W = 4)(input [W-1:0] a); logic [W:0] x; assign x = a; endmodule"},
		{"package import", "package p; typedef logic [3:0] n_t; localparam int K = 2; endpackage module m; import p::*; n_t x; assign x = K; endmodule"},
		{"scoped name", "package p; localparam int K = 2; endpackage module m; logic [3:0] x; assign x = p::K; endmodule"},
		{"enum member", "module m; typedef enum {A, B} e_t; e_t s; always_comb s = B; endmodule"},
		{"genvar", "module m; logic [3:0] x; for (genvar i = 0; i < 4; i++) begin : g assign x[i] = 1'b0; end endmodule"},
		{"loop variable", "module m; logic [3:0] x; always_comb for (int i = 0; i < 4; i++) x[i] = 1'b0; endmodule"},
		{"foreach variable", "module m; logic [3:0] a [4]; int s; always_comb foreach (a[i]) s = i; endmodule"},
		{"function argument", "module m; function int f(int a); return a; endfunction int x; initial x = f(1); endmodule"},
		{"system functions", "module m; int x; initial x = $clog2(8) + $bits(x); endmodule"},
		{"implicit net from assignment target", "module m(input a); assign y = a; assign z = y; endmodule"},
		{"implicit net from connection, used later", "module m(input a, input b); wire d; leaf u(a, b, c); assign d = c; endmodule module leaf(input a, input b, output c); endmodule"},
		{"implicit net from named connection", "module m(input a); leaf u(.p(a), .q(w)); assign a2 = w; endmodule module leaf(input p, output q); endmodule"},
		{"gate terminal", "module m(input a); and g (o, a, a); assign y = o; endmodule"},
		{"escaped identifier", "module m; reg \\cpu3 ; wire w = cpu3; endmodule"},
		{"module name as hierarchical root", `module top; initial $dumpports(top, "f"); endmodule`},
		{"scope argument of the time functions", `module top; time t; initial begin t = $timeunit(top); t = $timeprecision(top); t = $scale(top); end endmodule`},
		{"std classes", "module m; process p; initial begin p = process::self(); if (p.status == process::FINISHED) p.kill(); end endmodule"},
		{"pattern variables in a conditional expression", "module m; typedef union tagged { int I; void N; } u_t; u_t u; int r; initial begin r = u matches tagged I .n ? n : 0; r = u matches tagged I .n &&& (n > 1) ? n : -1; end endmodule"},
		{"binsof of a coverpoint bin is not an upward reference", "module m(input logic clk, input logic [3:0] a); covergroup cg @(posedge clk); cp: coverpoint a { bins x = {1}; } cx: cross cp, cp { bins s = binsof(cp.x); } endgroup endmodule"},
		{"dist default and const cast", "module m; class c; rand int a; constraint k { a dist { 1 := 1, default :/ 2 }; } endclass int x; initial x = const'(x); endmodule"},
		{"covergroup type method", "module m(input logic clk, input logic [3:0] a); covergroup cg @(posedge clk); coverpoint a; endgroup real r; initial r = cg::get_coverage(); endmodule"},
		{"process state type", "module m; process p; process::state s; initial begin s = p.status(); if (s == process::KILLED) p.kill(); end endmodule"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if ds := checkNames(t, tc.src); len(ds) != 0 {
				t.Fatalf("got %v", ds)
			}
		})
	}
}

func FuzzCheckNames(f *testing.F) {
	// Sizes that rest on parameters, judged without values for them (LRM 23.10).
	f.Add("package p; class K #(int V = 2); localparam int W = V; endclass endpackage module s #(int N = 2, type T = logic [N-1:0]) (input union packed {T a; logic [2:0] b;} q); localparam int L = p::K#(N)::W + $bits(T); localparam logic [N-1:0] C = '1; typedef enum logic [N:0] {A = N, B = '1} t; int e [N] = '{1, C, A, $size(e), $bits(q.a)}; logic [N-1:0][1:0] v = '{N{'1}}; struct {int a; T b [L];} r [2] = '{'{1, '{N{f(C)}}}, '{T: 1, int: 2, default: '{0: 1, N: 2, 1: 3}}}; function automatic T f(ref T x); T k [N-1] = '{default: v}; k = {x, C}; return k.sum() + {N{C}}; endfunction wire [N:1] g, h; wire [3:0] i; alias g = h = i; and a [N:1] (g, h, i); class c #(int M = N); int z [M-3] = '{M{1}}; randc T y; function void m(); v = {<<(M-3){z, v}}; endfunction endclass c #(5) o; if (N > 2) begin : b initial if (N == 3) e = '{1, 2}; else v = {>>{e}}; end assert property (@(posedge v) i ##[N:2] i [*N:3] |-> $past(i, N-2)); module n; int e [N] = '{1, 2}; endmodule n u(); endmodule module m; s u(.q()); s #(3) w(.q()); s #(.N(3), .T(int)) x(.q()); endmodule")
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
	// Parameter lists that make no specialization, before every kind of member,
	// and enums judged for specializations that are only named (LRM 8.25, 6.19).
	f.Add("class C #(int p = 1, type T = int); typedef enum {A = p, B = 1} e; localparam int q = p; class I; T x; endclass static function int f(); return p; endfunction endclass class D #(int p); typedef C#(p)::e e; localparam int q = C#(p, C#(p))::q; endclass module s #(int w = 1); class K #(int i = C#(1, 2)::q); logic [w:0] v; endclass K#(1) k; localparam int a = D#()::q + C#(.p(1), .p(2))::q + C#(.q(1))::f() + C#(int, 5)::A + C#($time)::B; if (C#(w)::q == D#(w)::q) begin : g C#(w)::I i; D::e x; end endmodule module m; s #(2) a(); s #(3) b(); initial a.k = b.k; endmodule")
	// A callee above a value of its name in a package (LRM 26.2), and local
	// formals that follow one with unpacked dimensions (LRM 16.8.2).
	f.Add("package p; class C #(int W = 1, type V = virtual bus#(W+1)); V v; virtual bus w; typedef enum {A = W, B = 2} e; e x; localparam int L = $bits(v.d) + $bits(w.d); class I; localparam int S = $bits(v.d); endclass endclass endpackage interface bus #(int W = 8); logic [p::C#(W)::L-1:0] d; logic [W-1:0] s; endinterface module m; p::C#(4, virtual bus#(4)) a; p::C#(4, virtual bus#(5)) b; localparam int X = p::C#(3)::L + p::C#(2)::I::S; if (X == 3) logic z; endmodule")
	f.Add("package p; class A #(int n = 1, type T = logic [n:0]); localparam int V = n + $bits(T); typedef enum int {E = V} e; T v; class In #(int k = n); localparam int I = V + k; endclass static function T g(T a); return a; endfunction static function int r(int k); return k <= 0 ? n : A#(n+1)::r(k-1); endfunction endclass endpackage module s #(int P = 1); class B #(int n = P) extends p::A#(n + P); static p::A#(n) h; typedef p::A#(n, B#(n+1)) H; localparam int U = p::A#(n)::In#(P)::I + $bits(h.v) + H::E + V + p::A#(n)::r(3); function void f(); h = this; v = h.g(v); endfunction endclass B#(2) b; for (genvar i = 0; i < 2; i++) begin : g class C #(int j = i); localparam int V = B#(i+j)::U; endclass logic [C#(3)::V:0] x; end endmodule module m; s #(3) a(); s c(); endmodule")
	f.Add("function int f(int a); return a; endfunction package p; function int g(); return f(1); endfunction int f; endpackage module m(output int o); int x; initial x = p::g() + f(2); int f; assign o = f; logic clk; sequence s(local input int a, b [2], c, d [1:0] = '{0, 0}); (1, c = a) ##1 c(1) ##1 b(1) ##1 d(1); endsequence assert property (@(posedge clk) s(x, '{x, x}, x)); endmodule")
	// Calls above a value of the same name declared below (LRM 6.5, 23.8.1),
	// and calls of a sequence's local variables and formals (LRM 16.8.2, 16.10).
	f.Add("function int f(int a); return a; endfunction module m; int x; initial x = f(1, 2); int f; if (1) begin : g initial x = f(1); int f; end logic clk; sequence s(local input int a, b, c); int y; (1, y = a) ##1 y(1) ##1 a(1) ##1 c(1); endsequence sequence t(u); u(1); endsequence assert property (@(posedge clk) s(x, x, x)); endmodule")
	f.Add("class D; function int v(int a); return a; endfunction endclass class C; rand int x; D o, g[2]; function int f(int a); return a; endfunction function int t(); int f; return randomize() with { x < f(1); } + randomize(null) with { x < f(2); }; endfunction endclass module leaf; int v; endmodule module m; leaf o(); leaf g[2](); int f; C h = new; initial begin void'(h.randomize() with { x < o.v(1) + g[1].v(1) + f(1); }); void'(h.randomize() with (x, g) { x < g[1].v(1); }); void'(std::randomize(f) with { f < o.v(1); }); end endmodule")
	f.Add("module m; logic clk, a; function int w(int x); return x; endfunction sequence s1; int z = w(1), w = 2, y = w(z) + z(1); (a, z = w) ##1 w(1); endsequence property p2(local input int b, c); int z = c(1); int w = b; (a, z = w) |-> c(1); endproperty assert property (@(posedge clk) s1); assert property (@(posedge clk) p2(1, 2)); endmodule")
	f.Add("package pk; sequence s1(local input int p); int z = p(1); (1, z = 1) ##1 z == 1; endsequence endpackage interface i; logic a; property q(local input int p); int y = 1, z = y(p) + p(2); (a, z = 1) |-> z == 1; endproperty endinterface")
	// Base classes and interface classes that lead back to themselves through
	// typedefs, scoped names and nested classes (LRM 8.13, 8.26).
	f.Add("package p;typedef A T class A extends T::B class B extends a")
	f.Add("package p typedef A::B T class A extends T ... class B extends C")
	f.Add("typedef class B; class A extends B; int x; endclass class B extends A; endclass class C; endclass module m; A a; C c; C r; initial begin r = 1 ? a : c; a.x = 1; end endmodule")
	f.Add("typedef interface class B; interface class A extends B, B; endclass interface class B extends A, A; endclass class C implements A, B; endclass module m; C c; endmodule")
	// A class that is its own base through a typedef or a qualified name (LRM 8.13).
	f.Add("package p; typedef class A; typedef A T; class A extends T; int x; function new(); super.new(); x = super.x; endfunction endclass typedef class B; class C extends p::B; endclass class B extends C; endclass endpackage module m; p::A a = new; initial a.x = 1; endmodule")
	// Type names written above a typedef of the same name, which name the type
	// of an enclosing scope, a wildcard import or nothing yet (LRM 26.3, 6.18,
	// 8.24), and the qualified forms that name no local typedef.
	f.Add("typedef int a_t; class K; typedef a_t a_t [$bits(a_t)]; typedef a_t b_t; typedef b_t a_t; a_t x; endclass module m; typedef a_t; typedef a_t a_t; if (1) begin : g localparam type T = a_t; typedef T a_t [2]; end K k; endmodule")
	f.Add("package q; typedef int c_t; endpackage package p; import q::*; localparam type T = c_t; typedef byte c_t; typedef struct { c_t f; } c_t; endpackage typedef int T; class C; extern function void f(T x); typedef real T; endclass function void C::f(T x); endfunction module m #(parameter type P = c_t); import p::*; typedef $unit::T T; typedef q::c_t c_t; c_t y; endmodule")
	f.Add("package p; typedef shortint a_t; int v_t; endpackage int a_t; parameter b_t = 3; module m; a_t z; b_t y; import p::*; localparam int W = $bits(a_t); v_t w; typedef byte a_t; typedef byte b_t; endmodule typedef int T; class C; extern function void f(T x); typedef real T; endclass function void C::f(C::T x); endfunction")
	f.Add("typedef int a_t; class B #(type T = shortint); typedef T a_t; endclass class D extends B; localparam int W = $bits(a_t); a_t v; class N; a_t n; endclass typedef byte a_t; endclass class K extends B#(byte); typedef a_t a_t; endclass interface class I; typedef int c_t; endclass interface class J extends I; typedef c_t c_t; endclass class P #(type Q = B) extends Q; c_t u; typedef int c_t; endclass module m; D d; K k; P#() p; endmodule")
	f.Add("typedef shortint a_t; typedef int C; parameter int v = 7; package p; typedef int a_t; parameter int v = 5; endpackage bind tgt chk #(.W($bits(a_t)), .T(a_t)) u(); module chk #(int W = 0, type T = logic); endmodule module tgt; localparam int X = $bits(a_t) + v + $bits(C); import p::*; localparam type a_t = byte; class C; endclass endmodule module top; tgt t(); endmodule")
	f.Add("class B; int k; endclass package p; class B; int k; endclass endpackage package q; import p::*; typedef class B; typedef interface class I; class A; B b; I i; function int f(); return b.j; endfunction endclass class B; int j; endclass interface class I; endclass endpackage module top; typedef class B; typedef struct s_t; typedef T; if (1) begin : g typedef class B; class A; B b; endclass class B; endclass end class B; endclass typedef struct packed { logic a; } s_t; localparam type T = int; q::A a = new; endmodule")
	f.Add("class C1; localparam int W = 1; typedef int T; endclass class C2; localparam int W = 2; typedef byte T; endclass class P #(int N = 0); localparam int W = N; endclass typedef C1 a_t; class C; localparam int W = 1; endclass class K; typedef a_t::T x_t; extern static function int f(); typedef C2 a_t; endclass function int K::f(); a_t::T v; return a_t::W; endfunction module top #(type Q = C1); localparam int W = a_t::W + C::W + $unit::a_t::W + P#(3)::W + Q::W; a_t::T v; typedef class a_t; class D extends a_t; endclass class a_t; localparam int W = 2; endclass class C; localparam int W = 2; endclass endmodule")
	f.Add("module m(input a); logic v; assign v = a & nosuch; leaf u(.p(zz)); endmodule")
	f.Add("package p; localparam int X = p::Y; endpackage module m; import p::*; initial $display(X, top); endmodule")
	f.Add("module m; for (genvar i = 0; i < 2; i++) begin : g assign y[i] = i; end endmodule")
	// Class parameter overrides that cannot be assigned to their parameter (LRM 6.20.2).
	f.Add("typedef enum {X, Y} e_t; class C #(e_t P = X, int N = 0); typedef int t; endclass class G #(type T = int); endclass module m; C #(1) a; C #(X, a) b; G #(C #(1, '{1})) g; typedef C #(.P(Y), .N(\"s\"))::t u; class E extends C #(1); endclass endmodule")
	// Members of a class that lead back to themselves through a specialization
	// of it, and ones that only seem to (LRM 6.18, 8.25).
	f.Add("class C #(int i = 0); typedef C#(1)::A A; endclass module m; C c; endmodule")
	f.Add("class C #(int i = 0); typedef C#(i+1)::A A; A v; function A f(A x); endfunction endclass module m; C#(2)::A x; int y = $bits(C#(3)::A); endmodule")
	f.Add("class C #(type T = int); typedef C#(C#(T))::A A; endclass class S #(string s = \"ab\"); typedef S#({s,s})::A A; endclass module m; C#(byte)::A x; S c; endmodule")
	f.Add("typedef class D; class C #(int i = 0); typedef struct { D#(2*i)::B x; D#(2*i+1)::B y; } A; endclass class D #(int i = 0); typedef C#(i+1)::A B [$]; endclass module m; C#(3)::A x; endmodule")
	f.Add("class C #(int i = 0, int j = $bits(C#(i+1)::A), type T = C#(i+1)::B); typedef logic [j:0] A; typedef int B; endclass module m; C#(2)::A x; endmodule")
	f.Add("typedef class C; class D; static C#(1) h; localparam int V = C#(1)::V; endclass class C #(int i = 0, logic [$bits(D::h.v):0] j = 0); logic v; localparam V = D::V; endclass module m; C#(3) c; int y = $bits(c.v); localparam X = C#(3)::V; endmodule")
	f.Add("class C #(int a = 1, int b = $bits(C#(a, 4)::A)); typedef logic [b-1:0] A; C#(a+1) n; endclass class W #(type T = int); typedef T X; endclass module m; W#(W#(C#(2)::A)::X)::X x; endmodule")
	// Lists of types, functions that recurse to an end or past the limit, and
	// cycles through the base class or a value alone.
	f.Add("class Nil; logic [7:0] v; endclass class Cons #(type T = Nil); static T t; typedef logic [$bits(t.v)+8:0] D; D v; endclass module m; Cons#(Cons#(Nil)) c; if ($bits(c.v) != 24) $error(\"w\"); endmodule")
	f.Add("class C #(int i = 0); static function int f(); if (i <= 7) return 1; return $bits(C#(i+1)::A) + $bits(C#(i/2)::A); endfunction localparam int F = f(); typedef logic [F-1:0] A; C#(i+1) h; A v; endclass module m; C#(8)::A x; C#(3) y; if ($bits(y.v) == 3) $error(\"w\"); endmodule")
	f.Add("class C #(string s = \"ab\"); static function int f(); if (s == \"ab\") return 1; return $bits(C#({4{s}})::A); endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; C#(\"abc\")::A x; endmodule")
	f.Add("module m; localparam int W = 3; class C #(int i = 5, int j = $bits(C#(i-1)::A)); static function int g(int a); return $bits(C#(i-1)::A) + a; endfunction localparam int W = int'(W) + 1; localparam int V = {2{C#(i+1)::V[3:0]}}; typedef logic [((i <= 0) ? 0 : g(W)):0] A; typedef logic [(i > 0 && g(j) > 0):0] B; endclass C#(3)::A x; C#(.i(2))::B y; endmodule")
	f.Add("class B #(type T = int); typedef T A; endclass class C #(int i = 0) extends B#(C#(i+1)::A); localparam int V = C#(i+1)::V; endclass module m; C#(2)::A x; logic [C#(2)::V:0] y; endmodule")
	f.Add("checker s endclass;s(0)0")
	f.Fuzz(func(t *testing.T, src string) {
		toks, _ := preprocessor.Preprocess("f.sv", src, nil)
		file, _ := parser.Parse("f.sv", toks)
		c := NewCompilation(Options{})
		c.AddFile(file)
		for _, d := range c.Model().CheckNames() {
			// Besides undeclared names it reports the few expressions that are
			// never legal, unsized constants in concatenations (LRM 11.4.12), and
			// types that cannot be (see CheckNames), class parameter values
			// that cannot be assigned to their parameter (LRM 6.20.2), and a
			// declaration after a use that a wildcard import supplied (LRM 26.3).
			// It reports a class parameter that depends on itself (LRM 6.20.1),
			// and a reference to a class member that is more than svparse follows.
			// An instance of a checker is compared with its ports (LRM 17.3).
			if d.Code != diag.CodeUndeclared && d.Code != diag.CodeInvalidExpression && d.Code != diag.CodeInvalidType && d.Code != diag.CodeNonStandard &&
				d.Code != diag.CodeNotConstant && d.Code != diag.CodeClassRule && d.Code != diag.CodeArgumentCount && d.Code != diag.CodeUnsizedConcat &&
				d.Code != diag.CodeIncompatibleTypes && d.Code != diag.CodeCastRequired && d.Code != diag.CodeDuplicateDeclaration &&
				d.Code != diag.CodeCircularParameter && d.Code != diag.CodeConstantLimit && d.Code != diag.CodeInvalidInstance {
				t.Fatalf("CheckNames reported %q", d.Code)
			}
		}
	})
}

func TestCheckNamesInClasses(t *testing.T) {
	accept := map[string]string{
		"members and methods": "class c; int x; static int n; function new(int v = 0); x = v; endfunction function void f(); x = n + this.x; endfunction endclass",
		"inherited members":   "class b; int v; protected int p; endclass class d extends b; function void f(); v = p; super.f2(); endfunction endclass",
		"parameterised base":  "class b #(type T = int); T v; endclass class d extends b#(int); function void f(); v = 1; endfunction endclass",
		"unknown base":        "class d extends not_here; function void f(); inherited_thing = 1; endfunction endclass",
		"type parameter base": "class d #(type B = int) extends B; function void f(); from_base = 1; endfunction endclass",
		"built-in methods":    "class c; rand int r; function void f(); int ok; ok = randomize(); r.rand_mode(0); srandom(1); pre_randomize(); endfunction endclass",
		"local scope":         "class c; int s; function int f(); return local::s; endfunction endclass",
		"extern method":       "class c; int n; extern function int e(int a); endclass function int c::e(int a); return a + n; endfunction",
		"nested types":        "class c; typedef enum {X, Y} en_t; localparam int LP = 3; en_t en = Y; class in; int iv; endclass function void f(int d = LP); in i; i = new; if (en == X) i.iv = d; endfunction endclass",
		"forward class":       "typedef class later; class b; later l; function void f(); l.run(); endfunction endclass class later; function void run(); endfunction endclass",
		"package members":     "package p; int pk; endpackage class c; import p::*; function void f(); pk = 1; endfunction endclass",
		"foreach and blocks":  "class c; int q[$]; function void f(); foreach (q[i]) begin int z; z = i; end endfunction endclass",
		"constraints":         "class c; rand int r; rand int a[4]; int lim; constraint k { r inside {[0:lim]}; r dist {1 := 2}; soft r > 1; unique {a}; foreach (a[i]) a[i] < lim + i; if (r > 1) { r < 10; } else r == 0; solve r before lim; } endclass",
		"external constraint": "class c; rand int r; int lim; constraint k; endclass constraint c::k { r < lim; foreach (r[i, j]) r > i; }",
		"constraint in a class with an unknown base": "class c extends missing; constraint k { x < from_base; } endclass",
	}
	for name, src := range accept {
		t.Run(name, func(t *testing.T) {
			if ds := checkNames(t, src); len(ds) != 0 {
				t.Fatalf("got %v", ds)
			}
		})
	}
	reject := map[string]string{
		"undeclared in a method":         "class c; int x; function void f(); x = nosuch; endfunction endclass",
		"undeclared call":                "class c; function void f(); nosuch_fn(); endfunction endclass",
		"undeclared in a member initial": "class c; int x = nosuch; endclass",
		"undeclared in a task":           "class c; task t(); #1 nosuch = 1; endtask endclass",
		"a member of a later class":      "class a; int x; endclass class b; function void f(); x = 1; endfunction endclass",
		"undeclared in a constraint":     "class c; rand int r; constraint k { r < nosuch; } endclass",
		"undeclared in an external one":  "class c; rand int r; constraint k; endclass constraint c::k { r < nosuch; }",
		"loop variable does not leak":    "class c; rand int a[4]; constraint k { foreach (a[i]) a[i] > 0; i > 1; } endclass",
		"in a resolvable base":           "class b; int v; endclass class d extends b; function void f(); v = 1; zz = 2; endfunction endclass",
	}
	for name, src := range reject {
		t.Run(name, func(t *testing.T) {
			if ds := checkNames(t, src); len(ds) == 0 {
				t.Fatal("expected an undeclared name")
			}
		})
	}
}

func TestCheckNamesInAssertions(t *testing.T) {
	accept := map[string]string{
		"sequence with arguments and a local": `module m(input clk, input a, input b, input [7:0] d); logic [7:0] q;
  sequence s1(x); @(posedge clk) x ##1 b; endsequence
  sequence s2; int v; (a, v = d) ##2 (q == v); endsequence
  property p1(logic y, int n = 2); @(posedge clk) y |-> ##n b; endproperty
  property p2; @(posedge clk) s1(a) |=> $rose(b) and (a throughout b[*2]); endproperty
  property p3; @(posedge clk) first_match(a ##[1:3] b) |-> s2; endproperty
  property p4; @(posedge clk) if (a) b else a; endproperty
endmodule`,
		"asserts": `module m(input clk, input rst, input a, input b);
  property p1; @(posedge clk) disable iff (rst) a |-> b; endproperty
  assert property (p1) else $error("x");
  assert property (@(posedge clk) a |-> ##1 b);
  cover property (@(posedge clk) a ##1 b);
  c1: cover property (p1);
  assume property (@(posedge clk) a != b);
  always @(posedge clk) assert (a || b);
endmodule`,
	}
	for name, src := range accept {
		t.Run(name, func(t *testing.T) {
			if ds := checkNames(t, src); len(ds) != 0 {
				t.Fatalf("got %v", ds)
			}
		})
	}
	reject := map[string]string{
		"in a property":          "module m(input clk, input a); property p; @(posedge clk) if (a) a else nosuch; endproperty endmodule",
		"in a property argument": "module m(input clk, input a); property p(z); @(posedge clk) z |-> nosuch; endproperty endmodule",
		"in an assertion":        "module m(input clk, input a); assert property (@(posedge clk) a |-> nosuch); endmodule",
		"in disable iff":         "module m(input clk, input a); assert property (@(posedge clk) disable iff (nosuch) a); endmodule",
		"formal does not leak":   "module m(input clk, input a); property p(z); @(posedge clk) z |-> a; endproperty assert property (@(posedge clk) z); endmodule",
	}
	for name, src := range reject {
		t.Run(name, func(t *testing.T) {
			if ds := checkNames(t, src); len(ds) == 0 {
				t.Fatal("expected an undeclared name")
			}
		})
	}
}

func TestCheckNamesInCoverageAndClocking(t *testing.T) {
	accept := map[string]string{
		"covergroup": `module m(input clk, input [3:0] a, input [3:0] b, input en); logic [3:0] data; int lim;
  covergroup cg (int w, ref logic [3:0] v) @(posedge clk);
    option.per_instance = 1;
    cp_a: coverpoint a iff (en) { bins lo = {[0:3]}; bins hi[] = {[4:w]}; bins few = a with (item < lim); ignore_bins ig = {15}; }
    cp_b: coverpoint b { bins t = (0 => 1 => 2); bins d = default; }
    cp_v: coverpoint v;
    x_ab: cross cp_a, cp_b { bins both = binsof(cp_a.lo) && binsof(cp_b.t); ignore_bins g = binsof(cp_a) intersect {1}; }
    cross a, data;
  endgroup
  covergroup sg with function sample(int s); coverpoint s; endgroup
endmodule`,
		"covergroup in a class": "class c; int x; bit clk; covergroup cg @(posedge clk); coverpoint x; endgroup endclass",
		"clocking block":        "module m(input clk, input a, output b); clocking cb @(posedge clk); default input #1 output #2; input a; output b; endclocking endmodule",
	}
	for name, src := range accept {
		t.Run(name, func(t *testing.T) {
			if ds := checkNames(t, src); len(ds) != 0 {
				t.Fatalf("got %v", ds)
			}
		})
	}
	reject := map[string]string{
		"coverpoint":      "module m(input clk, input a); covergroup cg @(posedge clk); coverpoint nosuch; endgroup endmodule",
		"bin range":       "module m(input clk, input [3:0] a); covergroup cg @(posedge clk); coverpoint a { bins b = {[0:nosuch]}; } endgroup endmodule",
		"cross":           "module m(input clk, input a); covergroup cg @(posedge clk); coverpoint a; cross a, nosuch; endgroup endmodule",
		"label not leaks": "module m(input clk, input a); covergroup cg @(posedge clk); lbl: coverpoint a; endgroup wire w = lbl; endmodule",
		"clocking signal": "module m(input clk); clocking cb @(posedge clk); input nosuch; endclocking endmodule",
		"clocking event":  "module m; clocking cb @(posedge nosuch); endclocking endmodule",
	}
	for name, src := range reject {
		t.Run(name, func(t *testing.T) {
			if ds := checkNames(t, src); len(ds) == 0 {
				t.Fatal("expected an undeclared name")
			}
		})
	}
}

// TestCheckNamesOutOfBlockConstructor resolves the body of "function C::new"
// (LRM 8.24) against its class: its properties, super.new and its arguments.
func TestCheckNamesOutOfBlockConstructor(t *testing.T) {
	src := `
class base; function new(int a); endfunction endclass
class c extends base;
  int x;
  extern function new(int v);
endclass
function c::new(int v);
  super.new(v);
  x = v + nosuch;
endfunction`
	ds := checkNames(t, src)
	if len(ds) != 1 || !strings.Contains(ds[0].Message, "nosuch") {
		t.Fatalf("got %v, want only nosuch reported", ds)
	}
}

// TestCheckNamesElabTaskArgs resolves the arguments of an elaboration system
// task (LRM 20.10.1).
func TestCheckNamesElabTaskArgs(t *testing.T) {
	ds := checkNames(t, "module m #(parameter W = 1); if (W == 0) $fatal(1, \"W %0d %0d\", W, nosuch); endmodule")
	if len(ds) != 1 || !strings.Contains(ds[0].Message, "nosuch") {
		t.Fatalf("got %v, want only nosuch reported", ds)
	}
}

// An unsized constant operand of a concatenation is a warning (LRM 11.4.12),
// once per concatenation; braces that hold elements of an unpacked array or a
// range list are not concatenations, and a replication's count is no operand.
func TestUnsizedConcat(t *testing.T) {
	warn := map[string]string{
		"unbased unsized": "module m(input [3:0] a, output [7:0] y); assign y = {'0, a}; endmodule",
		"procedural":      "module m(input [3:0] a); logic [7:0] y; always_comb y = {'0, a}; endmodule",
		"initializer":     "module m(input [3:0] a); logic [7:0] y = {'0, a}; endmodule",
	}
	for name, src := range warn {
		t.Run(name, func(t *testing.T) {
			var got []diag.Diagnostic
			for _, d := range checkNames(t, src) {
				if d.Code == diag.CodeUnsizedConcat {
					got = append(got, d)
				}
			}
			if len(got) != 1 || got[0].Severity != diag.Warning {
				t.Fatalf("got %v, want one unsized-concat warning", got)
			}
		})
	}
	// An unsized number is illegal (LRM 11.4.12); '0 and '1 are tolerated.
	illegal := map[string]string{
		"decimal":    "module m(input [3:0] a, output [35:0] y); assign y = {1, a}; endmodule",
		"based":      "module m(input [3:0] a, output [35:0] y); assign y = {'hF, a}; endmodule",
		"replicated": "module m(output [65:0] y); assign y = {2{1'b0, 1}}; endmodule",
		"twice":      "module m(input [3:0] a, output [67:0] y); assign y = {1, 2, a}; endmodule",
	}
	for name, src := range illegal {
		t.Run("illegal "+name, func(t *testing.T) {
			var got []diag.Diagnostic
			for _, d := range checkNames(t, src) {
				if d.Code == diag.CodeUnsizedConcat {
					got = append(got, d)
				}
			}
			if len(got) != 1 || got[0].Severity != diag.Error {
				t.Fatalf("got %v, want one unsized-concat error", got)
			}
		})
	}
	accept := map[string]string{
		"sized":             "module m(input [3:0] a, output [7:0] y); assign y = {4'h0, a}; endmodule",
		"replication count": "module m(input [3:0] a, output [7:0] y); assign y = {2{a}}; endmodule",
		"array parameter":   "module m; parameter int p[1:0] = {0, 0}; endmodule",
		"array variable":    "module m; int q[2] = {1, 2}; endmodule",
		"array assignment":  "module m; int q[2]; initial q = {1, 2}; endmodule",
		"queue":             "module m; int q[$]; initial q = {3}; endmodule",
		"covergroup":        "module m(input clk, input [3:0] a); covergroup cg @(posedge clk); cp: coverpoint a { bins b = {1, 2}; } cx: cross cp, cp { bins c = binsof(cp) intersect {1}; } endgroup endmodule",
		"inside":            "module m(input int a, output b); assign b = a inside {1, 2}; endmodule",
		"constraint":        "class c; rand int x; constraint k { x inside {1, 2}; x dist {0 := 1, 1 := 2}; } endclass",
	}
	for name, src := range accept {
		t.Run(name, func(t *testing.T) {
			for _, d := range checkNames(t, src) {
				if d.Code == diag.CodeUnsizedConcat {
					t.Fatalf("got %v", d)
				}
			}
		})
	}
}

// The bounds of a part-select and the width of an indexed one are constant
// expressions (LRM 11.5.1): a variable, port, loop variable, function argument
// or name in another module instance is an error there; a parameter, a genvar,
// the base of an indexed part-select, a type query and a sequence's formal are
// not.
func TestPartSelectBoundsAreConstant(t *testing.T) {
	reject := map[string]string{
		"variable":      "module m(input [7:0] a); int k; logic [3:0] y; assign y = a[k+3:k]; endmodule",
		"port":          "module m(input [7:0] a, input int k, output [3:0] y); assign y = a[k+3:k]; endmodule",
		"loop variable": "module m(input [7:0] a); logic [3:0] y; always_comb for (int i = 0; i < 1; i++) y = a[i+3:i]; endmodule",
		"argument":      "module m; function automatic logic [3:0] f(logic [7:0] v, int n); return v[n+3:n]; endfunction endmodule",
		"indexed width": "module m(input [7:0] a, input int k, output [3:0] y); assign y = a[0 +: k]; endmodule",
		"hierarchical":  "module c; localparam int N = 2; endmodule module m(input [7:0] a, output [3:0] y); c u (); assign y = a[u.N+3:u.N]; endmodule",
		// Only a queue's slice may vary (LRM 7.10.1): a fixed or dynamic
		// array's slice is as constant as a vector's (LRM 7.4.6, 11.5.1).
		"fixed array slice":   "module m; int a[8]; int b[2]; int k; initial b = a[k:k+1]; endmodule",
		"dynamic array slice": "module m; int a[]; int b[2]; int k; initial b = a[k:k+1]; endmodule",
		"queue element slice": "module m; logic [7:0] q[$]; logic [3:0] y; int k; initial y = q[0][k+3:k]; endmodule",
	}
	for name, src := range reject {
		t.Run(name, func(t *testing.T) {
			n := 0
			for _, d := range checkNames(t, src) {
				if d.Code == diag.CodeNotConstant {
					n++
				}
			}
			if n == 0 {
				t.Fatal("expected a not-constant error")
			}
		})
	}
	accept := map[string]string{
		"parameter":    "module m #(parameter int N = 2) (input [7:0] a, output [3:0] y); assign y = a[N+3:N]; endmodule",
		"genvar":       "module m(input [7:0] a, output [7:0] y); for (genvar i = 0; i < 2; i++) begin : g assign y[i*4+3:i*4] = a[i*4+3:i*4]; end endmodule",
		"indexed base": "module m(input [7:0] a, input int k, output [3:0] y); assign y = a[k +: 4]; endmodule",
		"type query":   "module m(input [7:0] a, output [7:0] y); assign y = a[$bits(a)-1:0]; endmodule",
		"sequence":     "module m(input clk, input [7:0] a); sequence s(v, n); v[n+3:n] == 0; endsequence assert property (@(posedge clk) s(a, 2)); endmodule",
		"interface":    "interface bus; localparam int N = 2; endinterface module m(bus b, input [7:0] a, output [3:0] y); assign y = a[b.N+3:b.N]; endmodule",
		// A queue's slice bounds are any integral expressions (LRM 7.10.1).
		"queue slice":                     "module m; int q[$]; int r[$]; int i, n; initial r = q[i:n-1]; endmodule",
		"queue slices in a concatenation": "module m; int q[$]; int i, n; initial q = {q[0:i-1], 5, q[i+1:n-1]}; endmodule",
		"queue member in a class":         "class c; int q[$]; function void f(int i, int n); q = {q[0:i-1], q[i+1:n-1]}; endfunction endclass",
		"queue typedef":                   "module m; typedef int iq_t[$]; iq_t q; int i; initial q = q[0:i]; endmodule",
	}
	for name, src := range accept {
		t.Run(name, func(t *testing.T) {
			for _, d := range checkNames(t, src) {
				if d.Code == diag.CodeNotConstant {
					t.Fatalf("got %v", d)
				}
			}
		})
	}
}

// A constant expression has no cond_predicate: a "&&&" clause or a "matches"
// clause in its ?: condition is reported as the rule of LRM 11.2.1 and A.8.3,
// not as an unsupported operator.
func TestConstantConditionalHasNoPredicateClauses(t *testing.T) {
	for name, src := range map[string]string{
		"&&&":     "module top; localparam int C = 1, D = 1; localparam int P = C &&& D ? 1 : 2; endmodule",
		"matches": "module top; localparam int C = 1; localparam int P = C matches 1 ? 1 : 2; endmodule",
	} {
		t.Run(name, func(t *testing.T) { checkNoPredicateClause(t, name, src) })
	}
	// With no ?: at all the message still reads as a rule.
	t.Run("bare &&&", func(t *testing.T) {
		checkNoPredicateClause(t, "&&&", "module top; localparam int C = 1, D = 1; localparam int P = (C &&& D); endmodule")
	})
}

func checkNoPredicateClause(t *testing.T, name, src string) {
	t.Helper()
	m, c := model(t, src)
	top := defScope(t, m, c, "top")
	_, ds := m.Eval(top, parseExprText(t, "P"), nil)
	found := false
	for _, d := range ds {
		if d.Code == diag.CodeNotConstant {
			found = true
			if d.Clause != "11.2.1" || !strings.Contains(d.Message, "no '"+name+"' clause") {
				t.Errorf("clause %q, message %q", d.Clause, d.Message)
			}
		}
	}
	if !found {
		t.Fatalf("expected a not-constant error, got %v", ds)
	}
}
