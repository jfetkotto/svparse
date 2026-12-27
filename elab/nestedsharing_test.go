package elab

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/sema"
)

// Which instance around a nested module is the outer one (LRM 23.4): the nearest
// above it of the module that declares it.
func TestNestedModuleOuterInstance(t *testing.T) {
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"two instances and the default", `module o #(int N = 1); module i; ` + says("N", "n") + ` endmodule i u(); endmodule
module top; o #(2) a(); o b(); o #(3) c(); o #(2) d(); endmodule`, []string{"n=1", "n=2", "n=3"}},
		{"instantiated by a sibling and in blocks", `module o #(int N = 1);
  module i #(int P = N); ` + says("N", "n") + says("P", "p") + ` module k; ` + says("P", "k") + ` endmodule k u(); endmodule
  module j; i u(); if (1) begin : g i #(1) v(); end endmodule
  j w(); for (genvar x = 0; x < 2; x++) begin : l i y(); end
endmodule
module top; o #(2) a(); o #(3) b(); endmodule`, []string{"k=1", "k=2", "k=3", "n=2", "n=3", "p=1", "p=2", "p=3"}},
		{"a recursion that ends", `module o #(int N = 1); module i; ` + says("N", "n") + ` if (N > 1) o #(N - 1) r(); endmodule i u(); endmodule
module top; o #(3) a(); endmodule`, []string{"n=1", "n=2", "n=3"}},
		{"a recursion that does not", `module o #(int N = 1); module i; o #(N) r(); endmodule i u(); endmodule
module top; o #(3) a(); endmodule`, []string{`module "o" instantiates itself with the same parameters at top.a.u.r`}},
		{"bind into the outer module and into a nested one", `module o #(int N = 1); module i; ` + says("N", "i") + ` endmodule module j; endmodule j u(); endmodule
module chk #(int C = 1); ` + says("C", "c") + ` endmodule
bind o i b(); bind j chk #(N) b();
module top; o #(2) a(); o #(3) c(); endmodule`, []string{"c=2", "c=3", "i=2", "i=3"}},
		{"interface and program", `module o #(int N = 1);
  interface f #(int Q = N); logic [N-1:0] d; ` + says("Q", "q") + says("$bits(d)", "d") + ` endinterface
  program p; logic [N-1:0] v; ` + says("$bits(v)", "v") + ` endprogram f x(); p y(); endmodule
module top; o #(2) a(); o #(3) b(); endmodule`, []string{"d=2", "d=3", "q=2", "q=3", "v=2", "v=3"}},
		{"an interface the outer module is connected to", `interface bus #(int W = 1); logic [W-1:0] d; typedef logic [W-1:0] t; localparam int L = W; endinterface
module o (bus p); module i; typedef p.t pt; ` + says("$bits(p.d)", "d") + says("p.L", "l") + says("$bits(pt)", "t") + ` endmodule i u(); endmodule
module top; bus #(2) x(); bus #(3) y(); o a(x); o b(y); o c(x); endmodule`, []string{"d=2", "d=3", "l=2", "l=3", "t=2", "t=3"}},
		{"a block of the outer module", `module o #(int N = 1); if (1) begin : g localparam int G = N; end
  module i; ` + says("g.G", "g") + ` endmodule i u(); endmodule
module top; o #(2) a(); o #(3) b(); endmodule`, []string{"g=2", "g=3"}},
		{"an enum of the nested module", `module o #(int N = 1); module i; enum {A = N, B} v; ` + says("B", "b") + ` enum bit [1:0] {C = N} w; endmodule i u(); endmodule
module top; o #(1) a(); o #(2) b(); o #(4) c(); endmodule`, []string{"b=2", "b=3", "b=x", `the value of enum member "C" does not fit the base type, which holds 0 to 3`}},
		{"a class of the outer module", `module o #(int N = 1, type T = logic); class C #(int Q = 1); logic [N-1:0] m; T t; static function int f(); return N * Q; endfunction endclass
  class D extends C #(1); endclass
  module i; C #(1) c; D d; ` + says("$bits(c.m)", "m") + says("C#(1)::f()", "f") + says("$bits(d.t)", "t") + ` endmodule i u(); endmodule
module top; o #(2, logic [1:0]) a(); o #(3, logic [2:0]) b(); endmodule`, []string{"f=2", "f=3", "m=2", "m=3", "t=2", "t=3"}},
		{"defparam on the nested instance", `module o #(int N = 1); module i #(int P = N); ` + says("P", "p") + says("N", "n") + ` endmodule i u(); i v(); defparam u.P = N - 1; endmodule
module top; o #(2) a(); o #(3) b(); endmodule`, []string{"n=2", "n=3", "p=1", "p=2", "p=3"}},
		{"the outer module as a top", `module o #(int N = 3); module i; ` + says("N", "n") + ` endmodule i u(); endmodule`, []string{"n=3"}},
		{"a name hidden by a local one", `module o #(int N = 2); module i; localparam int N = 1; ` + says("N", "n") + ` endmodule i u(); endmodule
module top; o #(3) a(); endmodule`, []string{"n=1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, opts := range []Options{{CheckAssignments: true}, {CheckAssignments: true, DisableSharing: true}} {
				d, ds := elaborate(t, c.src, opts)
				if got := said(ds); !slices.Equal(got, c.want) {
					t.Errorf("sharing off %v: got %q\nwant %q", opts.DisableSharing, got, c.want)
				}
				checkOuters(t, c.name, d)
			}
			compareSharing(t, c.name, c.src, Options{CheckAssignments: true})
		})
	}
}

// An outer parameter without a value, which was reported where it was given or
// which an element elaborated as it stands lacks, leaves what rests on it
// without one, and nothing more is said.
func TestNestedModuleWithoutAnOuterValue(t *testing.T) {
	const body = `; module i #(int P = N); localparam int K = P + N; logic [N-1:0] v; if (N == 1) $error("taken"); enum bit {A = N} e; endmodule i u(); endmodule
`
	_, ds := elaborate(t, "module o #(int N = 1)"+body+"module top; o #(nosuch) a(); endmodule", Options{CheckAssignments: true})
	if got, want := said(ds), []string{`"nosuch" is not declared`}; !slices.Equal(got, want) {
		t.Errorf("an override that fails: got %q, want %q", got, want)
	}
	// The instance beside it that has the default is still judged.
	for _, src := range []string{
		"module o #(int N = 1); module i; enum bit {A = N + 1} e; endmodule i u(); endmodule",
		"module o #(int N = 1); enum bit {A = N + 1} e; endmodule",
	} {
		_, ds = elaborate(t, src+" module top; o #(nosuch) a(); o b(); endmodule", Options{CheckAssignments: true})
		if got := said(ds); len(got) != 2 {
			t.Errorf("an override that fails beside the default: got %q, want two errors", got)
		}
	}
	_, ds = elaborate(t, "module o #(int N)"+body, Options{CheckAssignments: true})
	if got := said(ds); len(got) != 0 {
		t.Errorf("an element with no value for a parameter: got %q", got)
	}
}

// checkOuters requires each environment to lead to that of the instance around
// the module's declaration, and no other to lead anywhere.
func checkOuters(t testing.TB, name string, d *Design) {
	t.Helper()
	d.Walk(func(n *Node) bool {
		if n.Kind == KindInstance && n.Env != nil && n.Env.Outer != outerEnv(n) {
			t.Errorf("%s: %s leads to another outer instance", name, n.Path())
		}
		return true
	})
}

// Bodies of nested modules are shared between outer instances that read the
// same, in one instance and across them, and told apart otherwise.
func TestNestedModuleSharing(t *testing.T) {
	src := func(leaf, top string) string {
		return `module leaf; endmodule
module o #(int N = 1, type T = int, string S = "");
  module i #(int P = N); logic [N-1:0] v; localparam int K = N + P; ` + leaf + ` endmodule
  i a(); i b(); i #(N) c();
endmodule
module top; ` + top + " endmodule"
	}
	if n := compareSharing(t, "one", src("", "o #(2) x();"), Options{}); n != 1 { // b; c is given its P
		t.Errorf("%d bodies copied in one outer instance, want 1", n)
	}
	// A defparam keeps the outer instances from being copied whole.
	same := compareSharing(t, "equal", src("", "o x(); o y(); defparam x.N = 2; defparam y.N = 2;"), Options{})
	diff := compareSharing(t, "different", src("", "o x(); o y(); defparam x.N = 2; defparam y.N = 3;"), Options{})
	if same != 4 || diff != 2 {
		t.Errorf("%d bodies copied for equal outer values and %d for different ones, want 4 and 2", same, diff)
	}
	// A type of a block joins the outer environment while its body is built.
	block := `module o #(type Q = int, int N = 1); module i; localparam int K = N; endmodule
  i a(); i b(); if (1) begin : g localparam type T = logic [N-1:0]; T v; i c(); end i d(); endmodule
module top; o #(byte) x(); o #(byte) y(); defparam x.N = 2; defparam y.N = 2; endmodule`
	if n := compareSharing(t, "type of a block", block, Options{}); n != 7 {
		t.Errorf("%d bodies copied with a type in a block, want 7", n)
	}
	d := mustElab(t, src("leaf l();", "o #(2) x(); o #(3) y(); o #(2) z(); o #(2, byte) t();"), Options{})
	key := func(path string) string { return d.Find(path).SpecializationKey() }
	if key("top.x.a") != key("top.z.a") || key("top.x.a") != key("top.x.b") {
		t.Error("nested instances that read the same have different keys")
	}
	if key("top.x.a") == key("top.y.a") || key("top.x.a") == key("top.t.a") {
		t.Error("nested instances under different outer values have one key")
	}
	if key("top.x.a.l") != key("top.y.a.l") {
		t.Error("a module that is not nested is keyed by what is around it")
	}
}

// What asks about one instance is told its values, whichever was asked first.
func TestNestedModuleQueries(t *testing.T) {
	d := mustElab(t, `module o #(int N = 1, type T = logic); module i; T t; logic [N-1:0] v; endmodule i u(); endmodule
module top; o #(2, byte) a(); o #(3, int) b(); endmodule`, Options{CheckAssignments: true})
	m := d.Comp.Model()
	for range 2 {
		for path, want := range map[string][2]string{"top.a.u": {"logic[1:0]", "byte"}, "top.b.u": {"logic[2:0]", "int"}} {
			n := d.Find(path)
			for _, env := range []*sema.Env{n.Env, sema.NewEnvForks().Env(n.Env)} {
				in := m.NewInstance(env)
				for i, name := range []string{"v", "t"} {
					sym, _ := n.Scope.Own(name)
					if ty, _ := in.TypeOf(sym); strings.ReplaceAll(ty.String(), " ", "") != want[i] {
						t.Errorf("%s.%s is %s, want %s", path, name, ty, want[i])
					}
				}
			}
		}
	}
}

// randomNested is a design of modules with others nested in them, up to three
// deep, that read the parameters of all those around them and instantiate each
// other, with values set in every way.
func randomNested(rng *rand.Rand) string {
	var b strings.Builder
	id := 0
	pick := func(xs []string) string { return xs[rng.Intn(len(xs))] }
	var module func(name string, depth int, names, callees []string)
	module = func(name string, depth int, names, callees []string) {
		id++
		p := fmt.Sprintf("P%d", id)
		def := fmt.Sprint(1 + rng.Intn(3))
		if len(names) > 0 && rng.Intn(2) == 0 {
			def = pick(names)
		}
		fmt.Fprintf(&b, "module %s #(int %s = %s, type T%s = logic [%s:0]); ", name, p, def, p, def)
		names = append(slices.Clone(names), p)
		fmt.Fprintf(&b, "localparam int L%s = %s + %s; logic [%s:0] v; T%s t; enum {E%s = %s, F%s} e; assign v = %s; ", p, pick(names), pick(names), pick(names), p, p, pick(names), p, pick(names))
		names = append(names, "L"+p, "F"+p, "$bits(T"+p+")")
		if depth < 3 {
			for k := range rng.Intn(3) {
				c := fmt.Sprintf("%s_%d", name, k)
				module(c, depth+1, names, callees)
				callees = append(slices.Clone(callees), c)
			}
		}
		for k := range rng.Intn(4) {
			if len(callees) == 0 {
				break
			}
			ov := ""
			switch rng.Intn(3) {
			case 0:
				ov = "#(" + pick(names) + " % 4) "
			case 1:
				ov = fmt.Sprintf("#(%d) ", 1+rng.Intn(3))
			}
			switch c := pick(callees); rng.Intn(4) {
			case 0:
				fmt.Fprintf(&b, "if (%s > 2) begin : c%d %s %su(); end ", pick(names), k, c, ov)
			case 1:
				fmt.Fprintf(&b, "for (genvar g = 0; g < %s %% 3; g++) begin : l%d %s %su(); end ", pick(names), k, c, ov)
			default:
				fmt.Fprintf(&b, "%s %su%d(); ", c, ov, k)
			}
		}
		if depth == 0 {
			b.WriteString("endmodule\n")
		} else {
			b.WriteString("endmodule ")
		}
	}
	var tops []string
	for k := range 1 + rng.Intn(3) {
		name := fmt.Sprintf("o%d", k)
		module(name, 0, nil, tops)
		tops = append(tops, name)
	}
	b.WriteString("module top; ")
	for k := range 2 + rng.Intn(3) {
		o := pick(tops)
		if rng.Intn(3) == 0 {
			// Through a module between, whose defparam goes further down.
			fmt.Fprintf(&b, "mid%d t%d(); ", rng.Intn(2), k)
			continue
		}
		fmt.Fprintf(&b, "%s #(%d) t%d(); ", o, 1+rng.Intn(3), k)
	}
	b.WriteString("endmodule\n")
	for k := range 2 {
		fmt.Fprintf(&b, "module mid%d; %s u(); %s #(%d) w(); endmodule\n", k, pick(tops), pick(tops), 1+rng.Intn(3))
	}
	return b.String()
}

// Building every instance, sharing bodies and continuing an earlier elaboration
// after an edit all give one design.
func TestNestedModulesRandom(t *testing.T) {
	copied, nested := 0, 0
	for seed := range int64(300) {
		rng := rand.New(rand.NewSource(seed))
		src := randomNested(rng)
		name := fmt.Sprintf("seed %d", seed)
		opts := Options{CheckAssignments: true, MaxInstances: 3000}
		copied += compareSharing(t, name, src, opts)
		if seed%3 != 0 {
			continue
		}
		ed := newEditor(splitModules(src))
		for range 5 {
			inc, ids, scr, sds := ed.elaborate(opts)
			if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
				t.Fatalf("%s: incremental elaboration differs from scratch:\n%s\n%s", name, firstDifference(b, a), src)
			}
			checkLinks(t, name, inc)
			checkOuters(t, name, inc)
			inc.Walk(func(n *Node) bool {
				if n.Env != nil && n.Env.Outer != nil {
					nested++
				}
				return true
			})
			files := make([]string, 0, len(ed.srcs))
			for f := range ed.srcs {
				files = append(files, f)
			}
			slices.Sort(files)
			f := files[rng.Intn(len(files))]
			ed.srcs[f] = moduleEdits[rng.Intn(2)](ed.srcs[f], rng)
			if rng.Intn(2) == 0 {
				ed.srcs[f] = strings.Replace(ed.srcs[f], " = 1,", " = 2,", 1)
			}
		}
	}
	if copied < 500 || nested < 500 {
		t.Errorf("only %d bodies copied and %d nested instances", copied, nested)
	}
	t.Logf("%d bodies copied, %d nested instances", copied, nested)
}

// A module that holds a nested one is not taken over from the last design, even
// where a module of the nested one's name stands beside it.
func TestNestedModuleIncrementalWithTheSameName(t *testing.T) {
	ed := newEditor(map[string]string{
		"o.sv":   "module o #(int N = 1); module i; localparam int K = N; endmodule i u(); wrap w(); endmodule\n",
		"i.sv":   "module i; endmodule\n",
		"w.sv":   "module wrap; i u(); endmodule\n",
		"top.sv": "module top; o #(2) a(); o #(3) b(); endmodule\n",
	})
	for step := range 4 {
		inc, ids, scr, sds := ed.elaborate(Options{CheckAssignments: true})
		if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
			t.Fatalf("step %d:\n%s", step, firstDifference(b, a))
		}
		checkOuters(t, fmt.Sprint(step), inc)
		ed.srcs["top.sv"] = fmt.Sprintf("module top; o #(2) a(); o #(%d) b(); endmodule\n", 3+step%2)
	}
}

// The ports of a nested module's instance have the widths of the outer instance
// it is in (LRM 23.4), and a mismatch in one of them only is still found.
func TestNestedModulePortWidths(t *testing.T) {
	src := `module o #(int N = 1, int M = N) (input logic [M-1:0] p);
  module i (input logic [N-1:0] a); endmodule
  i u(.a(p));
endmodule
module top; logic [2:0] a; o #(2) x(a[1:0]); o #(3) y(a); `
	for _, opts := range []Options{{}, {DisableSharing: true}} {
		if _, ds := elaborate(t, src+"endmodule", opts); len(ds) != 0 {
			t.Errorf("widths that agree, sharing off %v: got %v", opts.DisableSharing, ds)
		}
		_, ds := elaborate(t, src+"o #(3, 2) z(a[1:0]); endmodule", opts)
		if len(ds) != 1 || ds[0].Code != "port-width-mismatch" {
			t.Errorf("one instance that differs, sharing off %v: got %v, want one mismatch", opts.DisableSharing, ds)
		}
	}
}

// BenchmarkElaborateNestedModules has outer instances of a few values, each with
// many instances of nested modules. With "defparam" the outer ones are built one
// by one, so what the nested ones share is found by their outer values.
func BenchmarkElaborateNestedModules(b *testing.B) {
	for _, way := range []string{"override", "defparam"} {
		var s strings.Builder
		s.WriteString(`module o #(int N = 1);
  typedef logic [N-1:0] vec;
  module deep #(int D = N); vec v; assign v = N'(D); endmodule
  module i #(int P = N); vec v; logic [P-1:0] w; localparam int K = N * P; assign v = w; for (genvar g = 0; g < 4; g++) begin : l deep #(g) d(); end endmodule
  for (genvar g = 0; g < 32; g++) begin : l i u(); i #(g % 4 + 1) x(); end
endmodule
module top;
`)
		for k := range 64 {
			if way == "override" {
				fmt.Fprintf(&s, "  o #(%d) u%d();\n", k%4+1, k)
			} else {
				fmt.Fprintf(&s, "  o u%d(); defparam u%d.N = %d;\n", k, k, k%4+1)
			}
		}
		s.WriteString("endmodule\n")
		b.Run(way, func(b *testing.B) {
			b.ReportAllocs()
			nodes := 0
			for range b.N {
				d, _ := elaborateLenient("n.sv", s.String(), Options{CheckAssignments: true})
				nodes = d.Count
			}
			b.ReportMetric(float64(nodes), "nodes")
		})
	}
}
