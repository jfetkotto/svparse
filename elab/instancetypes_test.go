package elab

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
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

// Two types of one declaration are called different only where the two paths to them
// are proven to reach two instances: both begin at a known place and go through
// nothing but instances and generate blocks. An interface port and a virtual
// interface stand for an instance somewhere else (LRM 25.3, 25.9), and a name found
// further up (LRM 23.8) may be of the instance that another path names. In each of
// the pairs of missed they are two, which is not reported (roadmap:
// names-with-no-type-by-path).
func TestPathsToInstances(t *testing.T) {
	const body = `typedef enum {A, B} e_t; typedef struct {int a;} s_t; e_t x; s_t s; e_t ar [2]; e_t q [$];
  function automatic void f(ref e_t z); endfunction function automatic void g(e_t z [2]); endfunction function automatic void k(e_t z); endfunction`
	const interfaces = `interface i; ` + body + ` modport mp (ref x, s, ar, q, import f, g, k); endinterface
module c (i p); IN_C endmodule
module cm (i.mp p); endmodule
module ca (i p [2]); endmodule
module c2 (i p); c y (p); endmodule
module chk (i p); endmodule
interface j (i p); i o (); endinterface
module cj (j p); endmodule
module t;
  parameter int P = 1;
  i q1 (), q2 (), qa [2] ();
  c u (q1), w (q2), ue (qa[1]); cm um (q1); ca uc (qa); c2 ud (q1), ue2 (qa[1]); j jj (q1); cj uj (jj);
  virtual i vi = q1;
  if (1) begin : g i qg (); c ug (qg); IN_G end
  for (genvar l = 0; l < 2; l++) begin : h i ql (); c uh (ql); IN_H end
  module nested; IN_N endmodule nested nn ();
  class K; function void go(); IN_K endfunction endclass
  IN_T
endmodule
bind t chk bc (q1);`
	const modules = `module n; IN_C endmodule
module m; ` + body + ` n o (); if (1) begin : b n o (); end IN_G endmodule
module leaf; ` + body + ` endmodule
module top2; leaf l1 (), l2 (); endmodule
module t; m u (); leaf l (), la [2][2] (); top2 v1 (), v2 (); parameter int P = 1;
  if (1) begin leaf un (); IN_H end
  IN_T
endmodule`
	pairs := func(s string) (out [][2]string) {
		for _, f := range strings.Fields(s) {
			a, b, _ := strings.Cut(f, "=")
			out = append(out, [2]string{a, b})
		}
		return out
	}
	for _, d := range []struct{ name, src, at, same, differ, missed string }{
		{"interfaces", interfaces, "IN_T",
			"q1=q1 q1=u.p u.p=ud.p ud.y.p=q1 ud.y.p=ud.p ud.y.p=u.p um.p=q1 um.p=u.p ue.p=qa[1] ue2.y.p=qa[1] uc.p[0]=qa[0] vi=q1 vi=u.p vi=vi" +
				" t.q1=q1 t.q1=u.p t.u.p=q1 $root.t.q1=q1 $root.t.u.p=$root.t.q1 $root.t.q1=t.q1 bc.p=q1 g.ug.p=g.qg t.g.qg=g.qg h[1].uh.p=h[1].ql h[P-1].ql=h[0].ql jj.p=q1 uj.p.p=q1 uj.p.o=jj.o",
			"q1=q2 qa[0]=qa[1] q1=qa[0] t.q1=q2 t.q1=t.q2 g.qg=q1 h[0].ql=h[1].ql h[0].ql=q1 $root.t.q1=$root.t.q2 jj.o=q1 t.jj.o=q2",
			"u.p=q2 u.p=w.p ue.p=qa[0] uc.p[0]=qa[1] uc.p[0]=uc.p[1] $root.t.q1=q2 bc.p=q2 h[0].uh.p=h[1].ql jj.p=jj.o"},
		{"in a module with a port", interfaces, "IN_C", "p=p p=c.p", "", "p=t.jj.o"},
		{"in a generate block", interfaces, "IN_G", "qg=g.qg qg=t.g.qg ug.p=qg q1=t.q1 g.ug.p=qg", "qg=q1 g.qg=t.q1 q1=q2", "ug.p=q1"},
		{"in a generate loop", interfaces, "IN_H", "ql=h[l].ql uh.p=ql ql=t.h[l].ql h[l].uh.p=h[l].ql", "ql=q1 h[l].ql=q1 h[l].ql=qa[0]", "uh.p=q1"},
		{"in a nested module", interfaces, "IN_N", "q1=t.q1 q1=u.p t.u.p=t.q1", "q1=q2 t.q1=q2 g.qg=q1", "u.p=q2"},
		{"in a class", interfaces, "IN_K", "q1=t.q1 q1=u.p vi=q1", "q1=q2 t.qa[0]=qa[1]", "u.p=q2"},
		{"modules", modules, "IN_T", "l=t.l la[0][1]=la[P-1][P] la[P][P]=t.la[1][1] $root.t.l=$root.t.l v1.l1=t.v1.l1 u=t.u",
			"l=la[0][0] la[0][1]=la[1][1] la[0][1]=la[1][0] v1.l1=v1.l2 v1.l1=v2.l1 t.v1.l1=l $root.t.v1.l1=$root.t.v2.l1", "$root.t.v1.l1=v2.l1"},
		{"from below", modules, "IN_C", "m=t.u m=u t.u=m u=t.u $root.t.u=m $root.t.u=t.u", "$root.t.l=$root.t.v1.l1", "t.l=t.v1.l1 t.l=v1.l1"},
		{"inside the instance", modules, "IN_G", "m=t.u u=m $root.t.u=m", "", ""},
		{"in an unnamed block", modules, "IN_H", "un=un u=t.u l=t.l", "l=t.v1.l1 un=l", ""},
	} {
		for verdict, list := range [][][2]string{pairs(d.same), pairs(d.differ), pairs(d.missed)} {
			for _, pq := range list {
				for _, use := range []struct{ code, clause string }{
					{"P.x = Q.x;", "6.19.3"}, {"P.x = Q.B;", "6.19.3"}, {"P.s = Q.s;", "6.22.3"}, {"P.ar = Q.ar;", "7.6"}, {"P.q = Q.q;", "7.6"},
					{"P.f(Q.x);", "13.5.2"}, {"P.g(Q.ar);", "7.6"}, {"P.k(Q.x);", ""},
				} {
					code := strings.NewReplacer("P.", pq[0]+".", "Q.", pq[1]+".").Replace(use.code)
					src := d.src
					if d.at != "IN_K" {
						code = "initial begin " + code + " end"
					}
					src = strings.Replace(src, d.at, code, 1)
					src = strings.NewReplacer("IN_C", "", "IN_G", "", "IN_H", "", "IN_N", "", "IN_K", "", "IN_T", "").Replace(src)
					var want []string
					// The arguments of a call through an index and an enumerator
					// behind one have no known instance either.
					byIndex := use.code == "P.x = Q.B;" && strings.Contains(pq[1], "[") || use.code == "P.g(Q.ar);" && strings.Contains(pq[0], "[")
					if verdict == 1 && use.clause != "" && !byIndex {
						want = []string{use.clause}
					}
					var got []string
					for _, c := range clauses(judgedFrom(t, src, "t", false)) {
						if !slices.Contains(got, c) {
							got = append(got, c)
						}
					}
					if !slices.Equal(got, want) {
						t.Errorf("%s, %s: want %q, got %q", d.name, code, want, got)
					}
				}
			}
		}
	}
}

// An interface port hides the name of the module it is a port of.
func TestPortNamedAsItsModule(t *testing.T) {
	const src = `interface leaf; typedef enum {A, B} e_t; e_t x; endinterface
interface i (leaf q); leaf x (); leaf y (); endinterface
module p (i p, leaf z); leaf x (); leaf y (); initial begin p.x.x = p.x.x; x.x = p.x.x; p.x.x = p.y.x; end endmodule
module m; leaf l (); i q (l); p u (q, l); endmodule`
	if ds := judged(t, src, false); len(ds) != 0 {
		t.Error(ds) // p.x and p.y are two, which is not looked at
	}
}

// The type that a type parameter is given may be one of another instance of the
// element that has the parameter: which it is, the path to the parameter does not
// say (LRM 6.20.3, 6.22).
func TestTypeParameterOfAnotherInstance(t *testing.T) {
	const decls = `interface i #(type T = int) (); typedef enum {A, B} e_t; typedef struct {e_t a; int b;} s_t; e_t x; T par; T arr [2]; s_t s; endinterface
module c (i p);
  typedef p.e_t e_t; typedef p.s_t s_t;
  i #(e_t) s1 (), s2 (); i #(s_t) r1 (), r2 (); e_t x;
  initial begin CODE end
endmodule
module m; i q (); c u (q); endmodule`
	for _, c := range []struct{ code, clause string }{
		{"s1.par = s2.par;", ""}, {"s1.par = p.x;", ""}, {"x = s1.par;", ""}, {"s1.arr = s2.arr;", ""}, {"r1.par = r2.par;", ""},
		{"r1.par.a = r2.par.a;", ""}, {"r1.par.a = s1.par;", ""}, {"s1.x = s2.x;", "6.19.3"}, {"r1.s.a = r2.s.a;", "6.19.3"},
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

// file is an include file that every `include reads.
type file string

func (f file) Resolve(name, _ string) (text, path string, err error) {
	return string(f), name, nil
}

// The variables of one declaration statement have one anonymous type, and no others
// do (LRM 6.22.1 c), also where another statement is at the same position: in the
// same file, included a second time.
func TestAnonymousTypeOfAStatement(t *testing.T) {
	for _, ty := range []struct{ name, decl, x, y, clause string }{
		{"enum", "enum {A, B} e, f, g;", "e", "g", "6.19.3"},
		{"struct", "struct {int a;} e, f, g;", "f", "g", "6.22.3"},
		{"union", "union {int a; byte b;} e, f, g;", "e", "f", "6.22.3"},
		{"enum of a struct", "typedef struct {enum {A, B} m, n;} s_t; s_t e, f;", "e.m", "f.n", "6.19.3"},
		{"struct of a struct", "typedef struct {struct {int a;} m, n;} s_t; s_t e, f;", "f.m", "e.n", "6.22.3"},
		{"enum of an anonymous struct", "struct {enum {A, B} m, n;} e, f;", "e.n", "f.m", "6.19.3"},
	} {
		for _, c := range []struct {
			name, src string
			same      bool
		}{
			{"one module", "module a; DECL endmodule module m; a u (); initial u.X = u.Y; endmodule", true},
			{"inside the module", "module m; DECL initial X = Y; endmodule", true},
			{"two modules", "module a; DECL endmodule module b; DECL endmodule module m; a u (); b v (); initial u.X = v.Y; endmodule", false},
			{"a module and an interface", "module a; DECL endmodule interface b; DECL endinterface module m; a u (); b v (); initial v.X = u.Y; endmodule", false},
		} {
			for _, by := range []struct{ name, first, decl string }{
				{"an include", "", "\n`include \"t.svh\"\n"},
				{"a macro", "`define D " + ty.decl + "\n", "\n`D\n"},
				{"itself", "", "\n" + ty.decl + "\n"},
			} {
				src := by.first + strings.NewReplacer("DECL", by.decl, "X", ty.x, "Y", ty.y).Replace(c.src)
				toks, _ := preprocessor.Preprocess("t.sv", src, file(ty.decl))
				f, errs := parser.Parse("t.sv", toks)
				if len(errs) != 0 {
					t.Fatal(src, errs)
				}
				comp := sema.NewCompilation(sema.Options{})
				comp.AddFile(f)
				ds := comp.Model().CheckStatements()
				_, more := Elaborate(t.Context(), comp, Options{Tops: []string{"m"}, CheckAssignments: true})
				var want, got []string
				if !c.same {
					want = []string{ty.clause}
				}
				for _, cl := range clauses(append(ds, more...)) {
					if !slices.Contains(got, cl) {
						got = append(got, cl)
					}
				}
				if !slices.Equal(got, want) {
					t.Errorf("%s, %s by %s: want %q, got %q", ty.name, c.name, by.name, want, got)
				}
			}
		}
	}
}
