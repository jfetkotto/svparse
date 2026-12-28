package elab

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// instanceTypes are the kinds of type that two instances do not share, declared as
// T with a value V of it, or in one declaration with the variables e and f.
var instanceTypes = []struct{ name, decl, value, clause string }{
	{"enum", "typedef enum {A, B} T; T e, f;", "A", "6.19.3"},
	{"enum with a base type", "typedef enum logic [N-1:0] {A, B} T; T e, f;", "A", "6.19.3"},
	{"anonymous enum", "enum {A, B} e, f;", "A", "6.19.3"},
	{"unpacked struct", "typedef struct {int a; logic [N-1:0] b;} T; T e, f;", "", "6.22.3"},
	{"anonymous unpacked struct", "struct {int a;} e, f;", "", "6.22.3"},
	{"unpacked union", "typedef union {int a; byte b;} T; T e, f;", "", "6.22.3"},
}

// A type declared in a design element is one type in each instance of it (LRM
// 6.22, 6.22.1), by whatever name of that instance it is reached: through its
// clocking blocks (LRM 14.3, 14.16), its generate and named blocks, its
// subroutines, and its own name. In another instance it is another type.
func TestTypesOfAnInstance(t *testing.T) {
	const element = `KIND a #(int N = 2) (input clk);
  DECL
  clocking cb @(posedge clk); inout e; output x = e; input y = f; endclocking
  if (1) begin : g RAW gx; end
  function void go(); static RAW v; endfunction
  initial begin : bl static RAW z; end
  INSIDE
endKIND
`
	for _, ty := range instanceTypes {
		raw, named := "T", strings.Contains(ty.decl, "typedef")
		if !named {
			raw = "int" // no other declaration has the type
		}
		for _, c := range []struct {
			name, kind, inside, outside string
			same                        bool
		}{
			{"in a module", "module", "initial begin USE end", "", true},
			{"in an interface", "interface", "initial begin USE end", "", true},
			{"in a task of an interface", "interface", "task go2(); USE endtask", "", true},
			{"in a program", "program", "initial begin USE end", "", true},
			{"in a class", "module", "class C; task go2(); USE endtask endclass", "", true},
			{"in a generate block", "module", "if (N == 2) begin : k initial begin USE end end", "", true},
			{"in a generate loop", "module", "for (genvar i = 0; i < 2; i++) begin : k initial begin USE end end", "", true},
			{"by its own name", "module", "initial begin OWN end", "", true},
			{"by its own name in a nested module", "module", "module n; initial begin OWN end endmodule n u ();", "", true},
			{"in a nested module", "module", "module n; initial begin USE end endmodule n u ();", "", true},
			{"from outside", "module", "", "initial begin AT_u_u END", true},
			{"in an interface from outside", "interface", "", "initial begin AT_u_u END", true},
			{"in a program from a program", "program", "", "program q; initial begin AT_m.u_m.u END endprogram q r ();", true},
			{"by the full name", "module", "", "initial begin AT_u_$root.m.u END", true},
			{"upward", "module", "", "module n; initial begin AT_u_m.u END endmodule n o ();", true},
			{"in an element of an array", "module", "", "initial begin AT_s[0]_s[0] END", true},
			{"in an iteration of a loop", "module", "", "initial begin AT_h[1].w_h[1].w END", true},
			{"in the iteration around it", "module", "", "LOOP", true},
			{"two instances", "module", "", "initial begin AT_u_w END", false},
			{"two interfaces", "interface", "", "initial begin AT_u_w END", false},
			{"two instances by the full name", "module", "", "initial begin AT_$root.m.u_$root.m.w END", false},
			{"two elements", "module", "", "initial begin AT_s[0]_s[1] END", false},
			{"an instance and an element", "module", "", "initial begin AT_u_s[1] END", false},
			{"two iterations", "module", "", "initial begin AT_h[0].w_h[1].w END", false},
			{"an instance and an iteration", "module", "", "initial begin AT_w_h[1].w END", false},
			{"a class", "module", "", "class C; task go2(); AT_u_w endtask endclass", false},
		} {
			targets, sources := []string{"P.f = ", "P.e = ", "P.cb.e <= ", "P.cb.x <= "}, []string{"Q.e", "Q.f", "Q.cb.e", "Q.cb.y"}
			if named {
				targets, sources = append(targets, "P.g.gx = ", "P.bl.z = ", "P.go.v = "), append(sources, "Q.g.gx", "Q.bl.z", "Q.go.v")
			}
			if ty.value != "" {
				sources = append(sources, "Q."+ty.value)
			}
			for i, l := range targets {
				for j, r := range sources {
					if i%2 != j%2 && i > 1 && j > 1 {
						continue // enough of them
					}
					if !c.same && (strings.Contains(l+r, ".bl.") || strings.Contains(l+r, ".go.") || r == "Q.A" && strings.Contains(c.outside, "[")) {
						continue // no type is known (roadmap: names-with-no-type-by-path)
					}
					use := l + r + ";"
					bare := strings.NewReplacer("P.", "", "Q.", "").Replace(use)
					src := strings.NewReplacer("KIND", c.kind, "DECL", ty.decl, "INSIDE", c.inside).Replace(element)
					src = strings.NewReplacer("OWN", strings.NewReplacer("P.", "a.", "Q.", "a.").Replace(use), "USE", bare).Replace(src)
					src = strings.ReplaceAll(src, "RAW", raw)
					out := c.outside
					if at, ok := strings.CutPrefix(out[max(strings.Index(out, "AT_"), 0):], "AT_"); ok {
						at, _, _ = strings.Cut(at, " ")
						p, q, _ := strings.Cut(at, "_")
						out = strings.Replace(out, "AT_"+at, strings.NewReplacer("P.", p+".", "Q.", q+".").Replace(use), 1)
						out = strings.Replace(out, "END", "end", 1)
					}
					loop := ""
					if out == "LOOP" {
						out, loop = "", "if (i == 0) initial begin "+strings.NewReplacer("P.", "w.", "Q.", "h[0].w.").Replace(use)+" end"
					}
					src += "module m; logic clk; a u (clk), w (clk), s [2] (clk); for (genvar i = 0; i < 2; i++) begin : h a w (clk); " + loop + " end " + out + " endmodule"
					var want []string
					if !c.same {
						want = []string{ty.clause}
					}
					if got := clauses(judged(t, src, false)); !slices.Equal(got, want) {
						t.Errorf("%s, %s, %s want %q, got %q\n%s", ty.name, c.name, use, want, got, src)
					}
				}
			}
		}
	}
}

// What is taken from a variable or function of an instance has a type of that
// instance too: a member, an element, a result, a formal argument (LRM 6.22).
func TestTypesOfPartsOfAnInstance(t *testing.T) {
	const decls = `package p; typedef enum {S0, S1} pe; endpackage
module a #(int N = 2, type P = int) ();
  typedef enum logic [N-1:0] {A, B} e_t; typedef struct {int i; e_t m; e_t n [2];} s_t; typedef union {int i; e_t m;} u_t;
  e_t e, ar [2], q [$], dy [], as [int]; s_t s, sa [2]; u_t u; p::pe pk; P par;
  function automatic e_t f(); return A; endfunction function automatic s_t fs(); return s; endfunction
  function automatic void r(ref e_t x); endfunction
  class K; e_t m; s_t s; function e_t g(); return m; endfunction function void put(e_t x); endfunction endclass
  K k = new, kk [2];
  module n; e_t o; typedef enum {X, Y} nt; nt c; endmodule n n1 (), n2 ();
endmodule
module m; typedef enum {T0, T1} t_t; a u (), w (); a #(2, t_t) v (), z (); t_t t; int i; initial begin CODE end endmodule`
	parts := []string{"e", "A", "ar[0]", "q[i]", "dy[1]", "as[7]", "s.m", "s.n[1]", "sa[1].m", "u.m", "f()", "fs().m", "k.m", "k.s.m"}
	for _, x := range parts {
		for _, c := range []struct {
			code, clause string
		}{
			{"u.e = u.X;", ""}, {"u.ar[1] = u.X;", ""}, {"u.s = '{1, u.X, '{u.X, u.A}};", ""}, {"u.q.push_back(u.X);", ""}, {"u.k.put(u.X);", ""},
			{"u.e = w.X;", "6.19.3"}, {"u.s.m = w.X;", "6.19.3"},
		} {
			src := strings.ReplaceAll(decls, "CODE", strings.ReplaceAll(c.code, "X", x))
			var want []string
			if c.clause != "" {
				want = []string{c.clause}
			}
			if got := clauses(judged(t, src, false)); !slices.Equal(got, want) {
				t.Errorf("%s of %s: want %q, got %q", c.code, x, want, got)
			}
		}
	}
	for _, c := range []struct{ code, clause string }{
		{"u.r(u.e);", ""}, {"u.r(w.e);", "13.5.2"}, {"u.ar = u.ar;", ""}, {"u.ar = w.ar;", "7.6"}, {"u.s = u.sa[0];", ""}, {"u.s = w.sa[0];", "6.22.3"},
		// Not types of the module (LRM 6.22.1, 6.22.2).
		{"u.pk = w.pk;", ""}, {"v.par = z.par;", ""}, {"v.par = t;", ""}, {"v.par = T1;", ""},
		// A nested module has those of the one around it.
		{"u.n1.o = u.n2.o;", ""}, {"u.n1.o = u.e;", ""}, {"u.n1.c = u.n1.X;", ""}, {"u.n1.c = u.n2.c;", "6.19.3"},
		// A handle does not say which instance its class is of.
		{"u.e = u.kk[1].m;", ""}, {"u.e = u.k.g();", ""}, {"u.kk[1].put(u.e);", ""},
		{"i = u.e; u.e = u.e.next();", ""}, {"i = u.e == u.A; i = u.e inside {u.A, u.B};", ""},
	} {
		var want []string
		if c.clause != "" {
			want = []string{c.clause}
		}
		if got := clauses(judged(t, strings.ReplaceAll(decls, "CODE", c.code), false)); !slices.Equal(got, want) {
			t.Errorf("%s: want %q, got %q", c.code, want, got)
		}
	}
}

// An explicit cast makes the type of the target of any other enum (LRM 6.19.4).
func TestCastToATypeOfTheInstance(t *testing.T) {
	const decls = `module a (input clk); typedef enum {A, B} T; T e; clocking cb @(posedge clk); inout e; output x = e; endclocking
  initial begin e = T'(cb.e); cb.e <= T'(1); cb.x <= T'(e + 1); e = T'(a.e); cb.x <= T'(w.e); a.e = T'(w.cb.e); end endmodule
module w; typedef enum {A, B} T; T e; logic clk; clocking cb @(posedge clk); input e; endclocking endmodule
module m; logic clk; a u (clk); w w (); endmodule`
	if ds := judged(t, decls, false); len(ds) != 0 {
		t.Error(ds)
	}
}

// A hierarchical name is legal in the operand of $bits (LRM 20.6.2), so in the size
// of a member of a class. From outside the instance that the class is of, the name
// has no known instance, and what rests on it is not judged; everything else is.
func TestSizeThatNamesAnotherInstance(t *testing.T) {
	const decls = `interface i #(int N = 3) (); logic [N-1:0] x; endinterface
module s #(int N = 2) (); logic [N-1:0] x; logic [3:0] f; endmodule
module a PARAMS (i p); s #(5) b (); i #(5) j (); s #(5) c [2] ();
  class K; logic [$bits(NAME)-1:0] q; int e [$bits(NAME)]; logic [$bits(b.f)-1:0] f; function automatic void r(ref logic [$bits(NAME)-1:0] x); endfunction endclass
  K k = new; logic [4:0] v; int e [5]; INSIDE
endmodule
module m; i #(5) j (); s #(9) b (); s #(9) c [2] (); a u (j); logic [4:0] v; int e [5]; initial begin OUTSIDE end endmodule`
	for _, name := range []string{"b.x", "j.x", "p.x", "c[1].x"} {
		for _, params := range []string{"", "#(int M = 1)"} {
			for _, c := range []struct{ inside, outside, clause string }{
				{"initial begin {>>{v}} = k.q; v = {>>{k.q}}; k.e = e; k.r(v); end", "", ""},
				{"", "{>>{v}} = u.k.q; v = {>>{u.k.q}};", ""},
				{"", "u.k.e = e; e = u.k.e; u.k.e = '{1, 2, 3, 4, 5}; u.k.r(v);", ""},
				{"", "{>>{v}} = u.k.f;", "11.4.14.3"},
			} {
				src := strings.NewReplacer("PARAMS", params, "NAME", name, "INSIDE", c.inside, "OUTSIDE", c.outside).Replace(decls)
				var want []string
				if c.clause != "" {
					want = []string{c.clause}
				}
				if got := clauses(judged(t, src, false)); !slices.Equal(got, want) {
					t.Errorf("%s, %s: want %q, got %q", name, fmt.Sprint(c), want, got)
				}
			}
		}
	}
}
