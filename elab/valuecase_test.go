package elab

import (
	"fmt"
	"strings"
	"testing"
)

// caseStatements are statements that are wrong with N = 32 and right with N = 8,
// but for the last ones, with the clause of the rule. In a branch that is not
// taken only those marked always are reported.
var caseStatements = []struct {
	name, clause, code string
	always             bool
}{
	{"pack", "11.4.14", "w = {<<{a}};", false},
	{"pack in parentheses", "11.4.14", "w = ({<<{a}});", false},
	{"nonblocking pack", "11.4.14", "w <= {<<{a}};", false},
	{"pack of an array", "11.4.14", "w = {>>{ar}};", false},
	{"unpack", "11.4.14.3", "{>>{ar}} = w;", false},
	{"unpack of a stream", "11.4.14.3", "{>>{ar}} = {<<{w}};", false},
	{"initializer", "11.4.14", "begin automatic logic [15:0] x = {<<{a}}; end", false},
	{"count", "10.9", "a8 = '{N{1}};", true},
	{"count of an initializer", "10.9", "begin automatic int x[8] = '{N{1}}; end", true},
	{"array size", "7.4.2", "begin int x[32-N]; end", true},
	{"union", "7.3.1", "begin union packed {logic [N-1:0] a; logic [7:0] b;} x; end", true},
	{"slice size", "11.4.14.2", "w = {<<(32-N){q}};", true},
}

// casePlaces are the places of a statement, S, in constant conditions, whether an
// instance with N = 32 runs it, and whether one with N = 8 does.
var casePlaces = []struct {
	code   string
	on, by bool
}{
	{"S", true, true},
	{"if (N == 32) S", true, false},
	{"if (N != 32) S", false, true},
	{"if (N == 32) ; else S", false, true},

	{"case (N) 32: S endcase", true, false},
	{"case (N) 8: S endcase", false, true},
	{"case (N) 8, 32: S endcase", true, true},
	{"case (N) 8, 16: S endcase", false, true},
	{"case (N) 32: ; default: S endcase", false, true},
	{"case (N) 8: ; default: S endcase", true, false},
	{"case (N) default: S 8: ; endcase", true, false},
	{"case (N) default: S 32: ; endcase", false, true},
	{"case (N) 32: ; 32: S endcase", false, false}, // the first match is taken
	{"case (N) 32: S 32: ; endcase", true, false},
	{"case (N) 8: ; N: S endcase", true, false},
	{"case (1) N == 32: S endcase", true, false},
	{"case (1) N == 8: ; default: S endcase", true, false},
	{"casez (N) 32'b10_0000: S endcase", true, false},
	{"casez (N) 32'b1?_????: S endcase", true, false},
	{"casez (N) 32'b?_1???: S endcase", false, true},
	{"casex (N) 32'b1x_xxxx: S endcase", true, false},
	{"casex (N) 32'b0x_xxxx: S endcase", false, true},
	{"case (N) inside [16:40]: S endcase", true, false},
	{"case (N) inside [16:$]: S endcase", true, false},
	{"case (N) inside [$:16]: S endcase", false, true},
	{"case (N) inside [$:16]: ; default: S endcase", true, false},
	{"case (N) inside 1, [2:9]: S endcase", false, true},

	{"if (N > 1) case (N) 32: S endcase", true, false},
	{"if (N > 1) case (N) 8: S endcase", false, true},
	{"if (N < 1) case (N) 32: S endcase", false, false},
	{"case (N) 32: if (N > 1) S endcase", true, false},
	{"case (N) 32: if (N < 1) S endcase", false, false},
	{"case (N) 8: if (N > 1) S endcase", false, true},
	{"case (N) 32: case (N) 8: ; default: S endcase endcase", true, false},
	{"case (N) 32: case (N) 32: ; default: S endcase endcase", false, false},

	{"case (q) 1: S endcase", true, true},
	{"case (q) 1: case (N) 32: S endcase endcase", true, false},
	{"case (q) 1: case (N) 8: S endcase endcase", false, true},
	{"case (N) 32: case (q) 1: S endcase endcase", true, false},
	{"case (N) 8: case (q) 1: S endcase endcase", false, true},
	{"case (N) q: ; 32: S endcase", true, true}, // not known where a variable may match
}

// A constant case decides what an instance runs as a constant if does (LRM
// 12.4, 12.5, 12.5.2, 12.5.4, 23.10), whatever the default is.
func TestConstantCaseIsJudgedLikeIf(t *testing.T) {
	const src = "module s #(int N = D) (input q); logic [15:0] w; logic [N-1:0] a; shortint ar [N/8]; int a8 [8]; initial begin CODE end endmodule module m; s #(I) u (1'b0); endmodule"
	for _, p := range casePlaces {
		for _, s := range caseStatements {
			for _, d := range []int{8, 32} {
				for _, n := range []int{8, 32} {
					full := strings.NewReplacer("CODE", strings.Replace(p.code, "S", s.code, 1), "= D", fmt.Sprint("= ", d), "(I)", fmt.Sprintf("(%d)", n)).Replace(src)
					bad := n == 32 && (p.on || s.always)
					if ds := judged(t, full, false); (len(ds) > 0) != bad || bad && ds[0].Clause != s.clause {
						t.Errorf("%s in %q, %d given %d: wrong is %v, got %v", s.name, p.code, d, n, bad, ds)
					}
				}
			}
		}
	}
}

// Legal statements are quiet in every place, reached or not.
func TestLegalStatementsInConstantCase(t *testing.T) {
	const src = "module s #(int N = D) (input q); logic [63:0] w; logic [N-1:0] a; shortint ar [N/8]; int a8 [N]; initial begin CODE end endmodule module m; s #(I) u (1'b0); endmodule"
	for _, p := range casePlaces {
		for _, s := range []string{"w = {<<{a}};", "{>>{ar}} = w;", "a8 = '{N{1}};", "w = {<<N{q}};"} {
			for _, v := range [][2]int{{8, 32}, {32, 8}, {8, 8}} {
				full := strings.NewReplacer("CODE", strings.Replace(p.code, "S", s, 1), "= D", fmt.Sprint("= ", v[0]), "(I)", fmt.Sprintf("(%d)", v[1])).Replace(src)
				if ds := judged(t, full, false); len(ds) > 0 {
					t.Errorf("%q in %q, %d given %d: %v", s, p.code, v[0], v[1], ds)
				}
			}
		}
	}
}

// A stream in parentheses is the same stream, on the right-hand side
// (LRM 11.4.14, A.8.4: primary).
func TestStreamInParentheses(t *testing.T) {
	const decls = "module m; logic [6:0] v; logic [2:0] w; wire [2:0] n; CODE endmodule"
	for _, tc := range []struct {
		code string
		bad  bool
	}{
		{"initial w = ({>>{v}});", true},
		{"initial w = (({<<{v}}));", true},
		{"initial w <= ({>>{v}});", true},
		{"initial v = ({>>{w}});", false},
		{"assign n = ({>>{v}});", true},
		{"assign n = ({>>{w}});", false},
		{"logic [2:0] x = ({>>{v}});", true},
		{"logic [6:0] x = ({>>{w}});", false},
		{"initial {>>{v}} = ({>>{w}});", true},
		{"initial {>>{w}} = ({>>{v}});", false},
		{"initial {>>{v}} = (w);", true},
	} {
		ds := judged(t, strings.Replace(decls, "CODE", tc.code, 1), false)
		clause := "11.4.14"
		if strings.Contains(tc.code, "}} = (") {
			clause = "11.4.14.3" // the stream is the target
		}
		if want := map[bool]int{true: 1}[tc.bad]; len(ds) != want || tc.bad && ds[0].Clause != clause {
			t.Errorf("%s: wrong is %v, got %v", tc.code, tc.bad, ds)
		}
	}
}

// What a stream reaches through an interface is as wide as the parameters of
// the instance reached make it: the expression of a modport (LRM 25.5.4), a
// signal of a clocking block (LRM 14.3, 14.5) and a function (LRM 13.4.1).
func TestWidthsThroughAnInterface(t *testing.T) {
	const decls = `interface J #(int P = D); logic [P-1:0] nq; endinterface
interface I #(int N = D, type T = logic) (input c);
  logic [N-1:0] q; T t; struct packed {logic [N-1:0] a; logic b;} s; J #(N) jj ();
  function automatic logic [N-1:0] f(); return 0; endfunction
  clocking cb @(posedge c); input q, t; input h = s.a; input k = {q, s.b}; endclocking
  modport m(input .z(q), .zt(t), .zs(s.a), .zc({q, s}), .zi(q[0]), input q, clocking cb);
endinterface
`
	// The width of each with N = n and T of n+4 bits.
	type member struct {
		name  string
		width func(n int) int
	}
	n := func(n int) int { return n }
	members := []member{
		{"q", n}, {"cb.q", n}, {"cb.h", n}, {"cb.k", func(n int) int { return n + 1 }}, {"cb.t", func(n int) int { return n + 4 }},
	}
	modport := append([]member{
		{"z", n}, {"zs", n}, {"zt", func(n int) int { return n + 4 }}, {"zc", func(n int) int { return 2*n + 1 }}, {"zi", func(int) int { return 1 }},
	}, members...)
	inside := append([]member{{"jj.nq", n}, {"f()", n}}, members...)
	for _, p := range []struct {
		name, src, path string
		members         []member
	}{
		{"instance", "module m; logic c; I #(O) i (c); USE endmodule", "i.", inside},
		{"array", "module m; logic c; I #(O) i [2] (c); USE endmodule", "i[1].", members},
		{"port", "module s(I j); USE endmodule module m; logic c; I #(O) i (c); s u (i); endmodule", "j.", members},
		{"generic port", "module s(interface j); USE endmodule module m; logic c; I #(O) i (c); s u (i); endmodule", "j.", members},
		{"array port", "module s(I j [2]); USE endmodule module m; logic c; I #(O) i [2] (c); s u (i); endmodule", "j[1].", members},
		{"virtual", "module m; logic c; virtual I #(O) i; USE endmodule", "i.", members},
		{"virtual in a class", "class C; virtual I #(O) i; endclass module m; C h; USE endmodule", "h.i.", members},
		{"hierarchical", "module a; logic c; I #(O) i (c); endmodule module m; a u (); USE endmodule", "u.i.", inside},
		{"root", "module a; logic c; I #(O) i (c); endmodule module m; a u (); USE endmodule", "$root.m.u.i.", inside},
		{"nested", "interface K; logic c; I #(O) i (c); endinterface module s(K j); USE endmodule module m; K k (); s u (k); endmodule", "j.i.", members},
		{"modport", "module s(I.m j); USE endmodule module m; logic c; I #(O) i (c); s u (i); endmodule", "j.", modport},
		{"modport array", "module s(I.m j [2]); USE endmodule module m; logic c; I #(O) i [2] (c); s u (i); endmodule", "j[1].", modport},
		{"modport passed on", "module r(I.m j); USE endmodule module s(I.m j); r v (j); endmodule module m; logic c; I #(O) i (c); s u (i); endmodule", "j.", modport},
		{"virtual modport", "module m; logic c; virtual I #(O).m i; USE endmodule", "i.", modport},
	} {
		for _, x := range p.members {
			for _, v := range [][2]int{{3, 3}, {3, 9}, {9, 3}} {
				w := x.width(v[1])
				// Exactly wide enough, one bit too few, and the size asked for.
				for _, use := range []struct {
					code, clause string
				}{
					{fmt.Sprintf("logic [%d:0] e; initial {>>{e}} = X;", w-1), ""},
					{fmt.Sprintf("logic [%d:0] e; initial {>>{e}} = X;", w), "11.4.14.3"},
					{fmt.Sprintf("logic [%d:0] e; initial e = {>>{X}};", w-1), ""},
					{fmt.Sprintf("logic [%d:0] e; initial {>>{e}} = $bits(X)'(1);", w-1), ""},
					{fmt.Sprintf("logic [%d:0] e; initial {>>{e}} = $bits(X)'(1);", w), "11.4.14.3"},
				} {
					src := decls + strings.NewReplacer("USE", strings.ReplaceAll(use.code, "X", p.path+x.name), "O)", fmt.Sprintf(".N(%d), .T(logic [%d:0]))", v[1], v[1]+3)).Replace(p.src)
					src = strings.ReplaceAll(src, "= D", fmt.Sprint("= ", v[0]))
					ds := judged(t, src, false)
					if want := min(len(use.clause), 1); len(ds) != want || want == 1 && ds[0].Clause != use.clause {
						t.Errorf("%s, %d given %d, %s: want LRM %q, got %v", p.name, v[0], v[1], strings.ReplaceAll(use.code, "X", p.path+x.name), use.clause, ds)
					}
				}
			}
		}
	}
}

// The formals of a function called by a hierarchical path have the types of the
// instance it is in (LRM 13.5, 23.6).
func TestFormalsThroughAPath(t *testing.T) {
	const src = "module l #(int N = 2); typedef int at [N]; function automatic int g(at x); return 0; endfunction endmodule module m; int a [3], b [2]; int i; l #(3) u (); initial i = PATHg(ARG); endmodule"
	for _, path := range []string{"u.", "m.u.", "$root.m.u."} {
		for arg, bad := range map[string]bool{"a": false, "b": true} {
			ds := judged(t, strings.NewReplacer("PATH", path, "ARG", arg).Replace(src), false)
			if (len(ds) > 0) != bad {
				t.Errorf("%sg(%s): wrong is %v, got %v", path, arg, bad, ds)
			}
		}
	}
}

// A class checked for each instance does not use up the limit on
// specializations, which would lose what is wrong with the others. The upward
// name keeps the instances from being checked as one.
func TestSpecializationLimitCountsAClassOnce(t *testing.T) {
	src := fmt.Sprintf(`class e #(int K = 1); int a [3]; int b [K]; function void f(); a = b; endfunction endclass
interface j; int x; endinterface
module s #(int N = 3); function automatic void f(ref logic [N-1:0] y); endfunction j i (); initial m.q = 1;
  class c #(int V = 1); function void g(); logic [2:0] z; f(z); i.x = 1; endfunction endclass c #(5) h = new;
endmodule
module last; e #(5) h = new; endmodule
module m; int q; for (genvar k = 0; k < %d; k++) begin : g s u (); end last z (); endmodule`, maxSpecializations+2000)
	comp := compile(t, map[string]string{"t.sv": src})
	_, ds := Elaborate(t.Context(), comp, Options{Tops: []string{"m"}, CheckAssignments: true})
	if len(ds) != 1 || ds[0].Clause != "7.6" {
		t.Errorf("want the assignment in e #(5), got %v", ds)
	}
}
