package elab

import (
	"fmt"
	"strings"
	"testing"
)

// typeRules are declarations of a class that the type T decides, with the types
// they are wrong for.
var typeRules = []struct {
	name, clause, body, out string
	wrong                   string // of "int", "byte", "real" and "logic [3:0]"
}{
	{"unique", "18.5.4", "rand T a; rand real r; constraint k { unique {a, r}; }", "", "int byte logic [3:0]"},
	{"unique with int", "18.5.4", "rand T a; rand int r; constraint k { unique {r, a}; }", "", "byte real logic [3:0]"},
	{"unique arrays", "18.5.4", "rand T a [2]; rand real r [3]; constraint k { unique {a, r[0:1]}; }", "", "int byte logic [3:0]"},
	{"unique dynamic array", "18.5.4", "rand T a []; rand byte r; constraint k { unique {a, r}; }", "", "int real logic [3:0]"},
	{"unique typedef", "18.5.4", "typedef T t; rand t a; rand byte r; constraint k { unique {a, r}; }", "", "int real logic [3:0]"},
	{"unique in an if", "18.5.4", "rand T a; rand int r; constraint k { if (r > 1) { unique {a, r}; } }", "", "byte real logic [3:0]"},
	{"unique in a foreach", "18.5.4", "rand T a [2]; rand int r; constraint k { foreach (a[i]) unique {a[i], r}; }", "", "byte real logic [3:0]"},
	{"unique out of block", "18.5.4", "rand T a; rand real r; extern constraint k;", "constraint d::k { unique {a, r}; }", "int byte logic [3:0]"},
	{"unique of one type", "", "rand T a, b, c [2]; constraint k { unique {a, b, c}; }", "", ""},
	{"randc", "18.4.2", "randc T a;", "", "real"},
	{"foreach", "18.5.7.1", "T a; function void f(); foreach (a[i]) begin end endfunction", "", "real"},
	{"foreach in a constraint", "18.5.7.1", "T a [2]; constraint k { foreach (a[i, j]) i == j; }", "", "real"},
}

// typePlaces give T, declared as D, the type I. Those marked both have an
// instance with the default too.
var typePlaces = []struct {
	name, src string
	both      bool
}{
	{"specialization", "class d #(type T = D); BODY endclass OUT module m; d #(I) h; endmodule", false},
	{"default", "class d #(type T = I); BODY endclass OUT module m; d h; endmodule", false},
	{"two specializations", "class d #(type T = D); BODY endclass OUT module m; d #(I) h; d g; endmodule", true},
	{"module", "module s #(type T = D) (); class d; BODY endclass OUT d h; endmodule module m; s #(I) u (); endmodule", false},
	{"two instances", "module s #(type T = D) (); class d; BODY endclass OUT d h; endmodule module m; s #(I) u (); s v (); endmodule", true},
	{"generate block", "module s #(type T = D) (); if (1) begin : g class d; BODY endclass OUT d h; end endmodule module m; s #(I) u (); endmodule", false},
	{"class in a class", "class o #(type T = D); class d; BODY endclass d h; endclass module m; o #(I) h; endmodule", false},
	{"base class", "class d #(type T = D); BODY endclass OUT class e #(type T = D) extends d #(T); endclass module m; e #(I) h; endmodule", false},
}

// What a type parameter decides is judged with the type each specialization and
// instance gives it (LRM 8.25, 23.10).
func TestTypesJudgedPerSpecialization(t *testing.T) {
	types := []string{"int", "byte", "real", "logic [3:0]"}
	for _, p := range typePlaces {
		for _, r := range typeRules {
			if r.out != "" && !strings.Contains(p.src, "OUT") {
				continue // a nested class has no name outside its own
			}
			for _, def := range types {
				for _, given := range types {
					src := strings.NewReplacer("= D", "= "+def, "(I)", "("+given+")", "= I", "= "+given, "BODY", r.body, "OUT", r.out).Replace(p.src)
					wrong := strings.Contains(r.wrong, given) || p.both && strings.Contains(r.wrong, def)
					ds := judged(t, src, false)
					if len(ds) != min(1, len(ds)) || (len(ds) > 0) != wrong || wrong && ds[0].Clause != r.clause {
						t.Errorf("%s, %s, %s given %s: wrong is %v, got %v", p.name, r.name, def, given, wrong, ds)
					}
				}
			}
		}
	}
}

// What is wrong whatever the type is, is reported where it is written, with no
// specialization at all.
func TestUniqueWrongWithAnyType(t *testing.T) {
	for src, bad := range map[string]bool{
		"class d #(type T = int); rand T a; rand real r; rand int i; constraint k { unique {a, r, i}; } endclass module m; endmodule":              true,
		"class d #(type T = int); rand real r; rand int i; extern constraint k; endclass constraint d::k { unique {r, i}; } module m; endmodule":   true,
		"class d #(int N = 3); rand bit [N-1:0] a; rand bit [3:0] b; constraint k { unique {a, b}; } endclass module m; endmodule":                 false,
		"class d #(int N = 3); rand bit [N-1:0] a; rand bit [3:0] b; rand byte c; constraint k { unique {a, b, c}; } endclass module m; endmodule": true,
		"class d #(type T = int); rand T a; rand real r; constraint k { unique {a, r}; } endclass module m; endmodule":                             false,
	} {
		for _, statically := range []bool{true, false} {
			if ds := judged(t, src, statically); (len(ds) > 0) != bad || len(ds) > 1 {
				t.Errorf("wrong is %v, got %v\n%s", bad, ds, src)
			}
		}
	}
}

// The terminals of an array of gates are one bit or as wide as the array, which
// "[N]" gives N gates as "[0:N-1]" does (LRM 28.3.6, 7.4.2).
func TestGateArrayOfASize(t *testing.T) {
	for _, dim := range []struct {
		text string
		size func(n int) int
	}{
		{"[N]", func(n int) int { return n }},
		{"[N-1:0]", func(n int) int { return n }},
		{"[1:N]", func(n int) int { return n }},
		{"[N+1]", func(n int) int { return n + 1 }},
		{"[3]", func(int) int { return 3 }},
		{"[N-3]", func(n int) int { return n - 3 }},
	} {
		for _, gate := range []string{"and g DIM (o, i, 1'b1);", "bufif0 g DIM (o, i, c);", "pullup g DIM (o);"} {
			for w := 1; w <= 5; w++ {
				for _, v := range [][2]int{{3, 3}, {3, 4}, {4, 3}, {5, 4}} {
					src := fmt.Sprintf("module s #(int N = %d) (); wire [%d:0] o, i; wire c; %s endmodule module m; s #(%d) u (); endmodule", v[0], w-1, strings.Replace(gate, "DIM", dim.text, 1), v[1])
					n, clause := dim.size(v[1]), ""
					if n < 1 {
						clause = "7.4.2"
					} else if w != 1 && w != n {
						clause = "28.3.6"
					}
					ds := judged(t, src, false)
					if (len(ds) > 0) != (clause != "") || clause != "" && ds[0].Clause != clause {
						t.Errorf("want LRM %q, got %v\n%s", clause, ds, src)
					}
				}
			}
		}
	}
}

// A name through an instance is of that instance, also where it is one of the
// module the name is written in (LRM 23.6, 23.10).
func TestNamesIntoAnotherInstanceOfTheModule(t *testing.T) {
	const decls = `module k #(int N = D) (); s #(N) sub (); endmodule
module s #(int N = D) (); logic [N-1:0] x; if (1) begin : b logic [N-1:0] y; end
  function automatic logic [N-1:0] f(); return 0; endfunction function automatic void r(ref logic [N-1:0] v); endfunction
  if (N == 5) begin : g INST logic [W-1:0] e; USE end endmodule
module m; s #(5) u (); endmodule`
	for _, p := range []struct{ inst, path string }{
		{"s #(I) sub ();", "sub."},
		{"if (1) begin : h s #(I) sub (); end", "h.sub."},
		{"k #(I) i ();", "i.sub."},
		{"s #(I) sub ();", "$root.m.u.g.sub."},
		{"", "s."}, // the instance itself
		{"", "m.u."},
	} {
		for _, use := range []string{"initial {>>{e}} = Px;", "initial {>>{e}} = Pb.y;", "initial {>>{e}} = Pf();", "initial {>>{e}} = $bits(Px)'(1);", "initial Pr(e);"} {
			for _, def := range []int{2, 3, 8} {
				for _, given := range []int{3, 8} {
					for _, w := range []int{3, 5, 8} {
						src := strings.NewReplacer("INST", p.inst, "USE", strings.ReplaceAll(use, "P", p.path)).Replace(decls)
						src = strings.NewReplacer("= D", fmt.Sprint("= ", def), "(I)", fmt.Sprintf("(%d)", given), "W-1", fmt.Sprint(w-1)).Replace(src)
						n := given
						if p.inst == "" {
							n = 5
						}
						wrong := w > n || strings.HasSuffix(use, "r(e);") && w != n
						if ds := judged(t, src, false); (len(ds) > 0) != wrong {
							t.Errorf("%d wide for %d: wrong is %v, got %v\n%s", w, n, wrong, ds, src)
						}
					}
				}
			}
		}
	}
}
