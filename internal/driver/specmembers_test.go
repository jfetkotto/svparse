package driver

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// memberShapes are classes with parameters that name members of others through
// their own (LRM 8.25), and modules that check what they are worth: "IS(e, v);"
// stands for a check that says so when e is v. classes comes before the module
// or, as a package, in a file of its own.
var memberShapes = []struct{ name, classes, module string }{
	{"localparam",
		`class A #(int n = 1); localparam int V = n + 100; endclass class B #(int n = 1); localparam int U = A#(n)::V; endclass`,
		`module m; IS(B#(5)::U, 105); IS(B#()::U, 101); IS(B#(1)::U, 101); endmodule`},
	{"typedef",
		`class A #(int n = 1); typedef logic [n-1:0] T; endclass class B #(int n = 1); typedef A#(n)::T T; typedef logic [$bits(A#(n)::T):0] S; endclass`,
		`module m; IS($bits(B#(5)::T), 5); IS($bits(B#(5)::S), 6); endmodule`},
	{"typedef of a specialization",
		`class A #(int n = 1); localparam int V = n + 100; typedef logic [n-1:0] T; T v; endclass class B #(int n = 1); typedef A#(n) H; localparam int U = H::V; static H h; localparam int L = $bits(h.v); typedef H::T T; endclass typedef A#(7) G;`,
		`module m; IS(B#(5)::U, 105); IS(B#(5)::L, 5); IS($bits(B#(5)::T), 5); IS(G::V, 107); IS($bits(G::T), 7); endmodule`},
	{"static handle",
		`class K #(int n = 1); logic [n-1:0] v; endclass class B #(int n = 1); static K#(n) h; typedef logic [$bits(h.v)-1:0] A; localparam int L = $bits(h.v); endclass`,
		`module m; IS($bits(B#(5)::A), 5); IS(B#(5)::L, 5); endmodule`},
	{"handles several deep",
		`class A #(int n = 1); logic [n-1:0] v; endclass class B #(int n = 1); A#(n) h; endclass class C #(int n = 1); B#(n+1) h; endclass class D #(int n = 1); C#(n+1) h; endclass`,
		`module m; D#(5) d; B#(5) b; IS($bits(d.h.h.h.v), 7); IS($bits(b.h.v), 5); endmodule`},
	{"static member",
		`class A #(int n = 1); static logic [n-1:0] v; endclass class B #(int n = 1); localparam int L = $bits(A#(n)::v); endclass`,
		`module m; IS(B#(5)::L, 5); IS($bits(A#(6)::v), 6); endmodule`},
	{"type parameter",
		`class K #(type T = byte); typedef T X; T v; localparam int W = $bits(T); endclass class B #(type T = int); static K#(T) h; localparam int W = K#(T)::W; typedef K#(T)::X X; typedef logic [$bits(h.v)-1:0] S; endclass`,
		`module m; IS(B#(logic [23:0])::W, 24); IS($bits(B#(logic [23:0])::X), 24); IS($bits(B#(logic [23:0])::S), 24); endmodule`},
	{"enum member",
		`class A #(int n = 1); typedef enum logic [n+3:0] {E0 = n, E1} en; endclass class B #(int n = 1); typedef A#(n)::en en; localparam int L = $bits(A#(n)::E0); localparam int M = A#(n)::E1; localparam int Q = $bits(en); endclass`,
		`module m; IS(B#(5)::L, 9); IS(B#(5)::M, 6); IS(B#(5)::Q, 9); endmodule`},
	{"method type",
		`class A #(int n = 1); typedef logic [n-1:0] T; static function T f(T a); return a; endfunction endclass class B #(int n = 1); static A#(n) h; localparam int L = $bits(h.f(0)); localparam int M = $bits(A#(n)::f(0)); endclass`,
		`module m; A#(5) a; IS(B#(5)::L, 5); IS(B#(5)::M, 5); IS($bits(a.f(0)), 5); endmodule`},
	{"method value",
		`class A #(int n = 1); localparam int V = n + 100; typedef logic [n-1:0] T; static function int h(int k); return k <= 0 ? n : h(k-1) + 1; endfunction endclass class B #(int n = 1); static function int f(int k); return A#(n)::V + k; endfunction static function int g(int k); A#(n)::T x; return $bits(x) + k; endfunction localparam int L = f(1); localparam int M = g(1); endclass`,
		`module m; IS(B#(5)::L, 106); IS(B#(5)::M, 6); IS(B#(5)::f(1), 106); IS(B#(5)::g(1), 6); IS(A#(3)::h(4), 7); endmodule`},
	{"nested class",
		`class A #(int n = 1); class In; localparam int IV = n + 1000; typedef logic [n+7:0] IT; endclass endclass class B #(int n = 1); localparam int L = A#(n)::In::IV; typedef A#(n)::In::IT T; endclass`,
		`module m; IS(B#(5)::L, 1005); IS($bits(B#(5)::T), 13); endmodule`},
	{"nested class with parameters",
		`class A #(int n = 7); localparam int V = 5; class K #(int k = n + 2); localparam int KV = V + k * 3; endclass endclass class B #(int n = 3) extends A#(1); endclass class C #(int n = 8); localparam int V = B#(3)::K#()::KV; localparam int Y = V + B#(3)::K#(7)::KV; endclass class I #(int i = 0); class In #(int k = 0); localparam int V = 100*i + k; endclass localparam int V = In#(In#(i)::V)::V; endclass`,
		`module m; IS(C#()::V, 14); IS(C#()::Y, 40); IS(I#(3)::V, 603); endmodule`},
	{"class around",
		`class A #(int n = 1); localparam int V = n + 100; endclass class B #(int n = 1); class I; localparam int L = A#(n)::V; endclass localparam int M = I::L; endclass`,
		`module m; IS(B#(5)::M, 105); IS(B#(5)::I::L, 105); endmodule`},
	{"base with a value",
		`class A #(int n = 1); localparam int V = n + 100; typedef logic [n-1:0] T; T v; endclass class B #(int n = 1) extends A#(n); localparam int L = V; typedef logic [$bits(v)-1:0] S; endclass class E extends A#(9); localparam int L = V; endclass`,
		`module m; B#(5) b; E e; IS(B#(5)::L, 105); IS($bits(B#(5)::S), 5); IS(B#(5)::V, 105); IS($bits(B#(5)::T), 5); IS($bits(b.v), 5); IS(E::V, 109); IS(E::L, 109); IS($bits(e.v), 9); endmodule`},
	{"base with a type",
		`class C #(type T = bit); typedef T X; T v; endclass class D #(type P = real) extends C#(P); endclass class F #(int i = 0) extends C#(logic [i:0]); endclass`,
		`module m; D#(logic [23:0]) d; IS($bits(D#(logic [23:0])::X), 24); IS($bits(d.v), 24); IS($bits(F#(6)::T), 7); endmodule`},
	{"type argument inside",
		`class Nil; logic [7:0] v; endclass class W #(int w = 1); typedef logic [w-1:0] A; endclass class Cons #(type T = Cons#(Nil)); static T t; typedef W#($bits(t.v)+8)::A D; D v; endclass class F #(type T = Nil); static T t; typedef W#($bits(t.v)+8)::A D; D v; endclass class G #(int z = 0); static F#(F#(Nil)) h; typedef logic [$bits(h.v):0] A; A v; endclass`,
		`module m; Cons#() c; Cons#(Nil) d; G#() g; IS($bits(c.v), 24); IS($bits(d.v), 16); IS($bits(g.v), 25); endmodule`},
	{"default from another parameter",
		`class P #(int a = 1, int b = a*2); localparam int V = a*100 + b; endclass class B #(int n = 1); localparam int U = P#(n)::V; localparam int X = P#(.b(n))::V; endclass class T #(int i = 0, type U = logic [i:0]); U v; endclass`,
		`module m; T#(6) t; IS(B#(5)::U, 510); IS(B#(5)::X, 105); IS(P#(5)::V, 510); IS(P#(.a(8), .b(10))::V, 810); IS($bits(t.v), 7); endmodule`},
	{"default that is an earlier type",
		`class L; logic [6:0] v; endclass class P #(type X = L, type Y = X); static Y y; typedef logic [$bits(y.v)-1:0] A; A v; endclass`,
		`module m; P#(L) q; IS($bits(q.v), 7); endmodule`},
	{"type argument of a package",
		`package q; class L; logic [2:0] v; endclass class K #(type T = L); static T t; logic [$bits(t.v):0] v; endclass endpackage`,
		`module m; import q::K; K#(q::K#(q::L)) a; localparam int S = $bits(a.v); IS(S, 5); IS($bits(a.v), 5); endmodule`},
	{"own name",
		`class B #(int n = 1); typedef logic [n-1:0] T; localparam int X = $bits(B::T); static B h; T v; localparam int Y = $bits(h.v); localparam int Z = $bits(B#(n+1)::T); endclass`,
		`module m; IS(B#(5)::X, 5); IS(B#(5)::Y, 1); IS(B#(5)::Z, 6); endmodule`},
	{"value that ends the recursion",
		`class F #(int n = 1); localparam int V = (n <= 1) ? 1 : n * F#(n-1)::V; endclass class R #(int i = 0); static function int f(); return (i <= 0) ? 1 : i * R#(i-1)::f(); endfunction endclass`,
		`module m; IS(F#(4)::V, 24); IS(R#(4)::f(), 24); endmodule`},
	{"packages with one name",
		`package q; class A #(int n = 1); localparam int V = 10*n; logic [n:0] v; endclass endpackage package r; class A #(int n = 1); localparam int V = n; logic [n-1:0] v; endclass endpackage package s; class H #(int n = 2); static q::A#(n) x; static r::A#(n) y; localparam int S = q::A#(n)::V + r::A#(n)::V; localparam int L = 100*$bits(x.v) + $bits(y.v); endclass endpackage`,
		`module m; IS(s::H#(4)::S, 44); IS(s::H#(4)::L, 504); IS(q::A#(4)::V, 40); typedef r::A#(6) t; IS(t::V, 6); endmodule`},
	{"parameter of the module",
		`class A #(int n = 1); localparam int V = n + 100; logic [n-1:0] v; endclass`,
		`module s #(int P = 1, int C1 = 0, int CV = 0, int NV = 0, int BU = 0); class C #(int i = 0); typedef logic [P+i:0] A; localparam int V = P*10 + i; A v; endclass class N; localparam int V = P; typedef logic [P:0] A; A v; endclass class B #(int n = 1); localparam int U = A#(n+P)::V; static A#(P) h; localparam int L = $bits(h.v); endclass C#(1) c; N nn; IS($bits(C#(1)::A), C1); IS(C#(1)::V, CV); IS($bits(c.v), C1); IS(N::V, P); IS($bits(N::A), NV); IS($bits(nn.v), NV); IS(B#(5)::U, BU); IS(B#(5)::L, P); endmodule module m; s #(3, 5, 31, 4, 108) a(); s #(6, 8, 61, 7, 111) b(); s #(.C1(3), .CV(11), .NV(2), .BU(106)) d(); endmodule`},
	{"parameter of an interface", ``,
		`interface f #(int P = 1, int R = 0); class C #(int i = 0); logic [P+i:0] v; localparam int V = P*10 + i; endclass C#(1) c; IS($bits(c.v), R); IS(C#(2)::V, P*10 + 2); endinterface module m; f #(4, 6) i(); f #(.R(3)) j(); endmodule`},
	{"genvar", ``,
		`module m; for (genvar g = 2; g < 4; g++) begin : gg localparam int LP = g*2; class C #(int i = 0); localparam int V = g*10 + LP + i; typedef logic [LP+i:0] A; A v; endclass class B #(int n = 1); localparam int V = C#(n)::V; endclass C#(1) c; IS(C#(1)::V, g == 2 ? 25 : 37); IS($bits(C#(1)::A), g == 2 ? 6 : 8); IS($bits(c.v), g == 2 ? 6 : 8); IS(B#(5)::V, g == 2 ? 29 : 41); end endmodule`},
}

var isCheck = regexp.MustCompile(`IS\((.*?), ([^,;]*)\);`)

// checked writes out the checks of values in src. want has what they say if
// all are right, each once however many instances make it.
func checked(src string) (out string, want []string) {
	out = isCheck.ReplaceAllStringFunc(src, func(s string) string {
		x := isCheck.FindStringSubmatch(s)
		n := len(want)
		want = append(want, fmt.Sprintf("$warning: right %d", n))
		return fmt.Sprintf(`if ((%s) == (%s)) $warning("right %d"); else $error("wrong %d: %%0d", %s);`, x[1], x[2], n, n, x[1])
	})
	slices.Sort(want)
	return out, want
}

// TestMembersThroughParameters checks the value or type of what a class with
// parameters names through them, looked at as one specialization or another.
func TestMembersThroughParameters(t *testing.T) {
	for _, tc := range memberShapes {
		t.Run(tc.name, func(t *testing.T) {
			module, want := checked(tc.module)
			orders := [][]string{{tc.classes + " " + module}}
			if tc.classes != "" {
				pkg, use := tc.classes, module
				if !strings.Contains(pkg, "package ") {
					pkg, use = "package p; "+pkg+" endpackage", "import p::*; "+module
				}
				orders = append(orders, []string{pkg, use}, []string{use, pkg})
			}
			for _, files := range orders {
				for _, queryFirst := range []bool{false, true} {
					got, wrong := throughMessages(t, queryFirst, files...)
					if got = slices.Compact(got); len(wrong) > 0 || !slices.Equal(got, want) {
						t.Errorf("queries first %v: %q\nright %q\nwrong %q", queryFirst, files, got, wrong)
					}
				}
			}
		})
	}
}

// Whether two specializations are one type is decided by the values they have
// (LRM 8.25, 6.22), wherever they are written.
func TestSpecializationsNamedInsideAClassAreTypes(t *testing.T) {
	const (
		a   = `class A #(int n = 1); endclass class B #(int n = 1); static A#(n) h; static A#(5) k; static function A#(n) g(); return h; endfunction endclass `
		not = "cannot assign A#(n=32'sh0000000%d) to A#(n=32'sh0000000%d) (8.14)"
	)
	for _, tc := range []struct {
		name, src string
		want      []string
	}{
		{"same value", a + `module m; B#(5) b; A#(5) x; initial begin x = b.h; x = B#(5)::g(); b.h = x; b.h = b.k; end endmodule`, nil},
		{"other value", a + `module m; B#(5) b; A#(6) x; initial x = b.h; endmodule`, []string{fmt.Sprintf(not, 5, 6)}},
		{"of a method", a + `module m; A#(5) x; initial x = B#(6)::g(); endmodule`, []string{fmt.Sprintf(not, 6, 5)}},
		{"in the class", `class A #(int n = 1); endclass class B #(int n = 1); static A#(n) h; static A#(5) k; static function void f(); h = k; endfunction endclass module m; B#(5) b; B#(6) c; endmodule`, []string{fmt.Sprintf(not, 5, 6)}},
		{"in the class only declared", `class A #(int n = 1); endclass class B #(int n = 1); static A#(n) h; static A#(5) k; static function void f(); h = k; endfunction endclass module m; endmodule`, nil},
		{"default worked out", `class N #(int n = 4, int m = n*2); endclass class box #(type T = int); endclass class pair #(type K = int, type V = box#(K)); endclass module m; N#(8) x; N#(8, 16) y; pair#(byte) p; pair#(byte, box#(byte)) q; initial begin x = y; p = q; end endmodule`, nil},
		{"enum", `class C #(int i = 1); typedef enum logic [3:0] {X = i, Y} e; e v; endclass class B #(int n = 1); C#(n)::e w; C#(n) h; function void f(); w = C#(n)::X; h.v = w; endfunction endclass module m; C#(3)::e v; B#(3) b; C#(3) c; initial begin v = C#(3)::X; b.w = v; b.h = c; v = b.h.v; end endmodule`, nil},
		{"module parameter", `class A #(int n = 1); endclass module s #(int P = 1); class K #(int i = 0); A#(P) a; A#(3) b; function void f(); a = b; endfunction endclass K#(1) k; endmodule module m; s #(3) x(); s #(4) y(); endmodule`, []string{fmt.Sprintf(not, 3, 4)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, queryFirst := range []bool{false, true} {
				if got := specMessages(t, queryFirst, tc.src); !slices.Equal(got, tc.want) {
					t.Errorf("queries first %v: %s\ngot  %q\nwant %q", queryFirst, tc.src, got, tc.want)
				}
			}
		})
	}
}
