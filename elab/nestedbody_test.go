package elab

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// nestedRow is a source of several lines, and the lines with an error: those
// slang reports, but where differs says why not. A line that an elaboration task
// marks says which values an instance has.
type nestedRow struct {
	name, src string
	want      []int
	differs   string
}

func checkNestedRows(t *testing.T, rows []nestedRow) {
	t.Helper()
	for _, r := range rows {
		for _, off := range []bool{false, true} {
			_, ds := elaborate(t, r.src, Options{CheckAssignments: true, DisableSharing: off})
			var lines []int
			for _, d := range ds {
				lines = append(lines, d.Range.Line+1)
			}
			slices.Sort(lines)
			if lines = slices.Compact(lines); !slices.Equal(lines, r.want) {
				t.Errorf("%s (sharing off %v): errors on lines %v, want %v\n%v", r.name, off, lines, r.want, ds)
			}
		}
	}
}

// implicitRows say which nested elements have an implicit instance: a module or
// program that has no ports and is instantiated nowhere (LRM 23.4, 24.3), whose
// parameters all have a default (LRM 6.20.1), and no interface (LRM 25.3).
var implicitRows = []nestedRow{
	{"no port list", "module top;\n module i; $error(\"i\"); endmodule\nendmodule", []int{2}, ""},
	{"an empty port list", "module top;\n module i(); $error(\"i\"); endmodule\nendmodule", []int{2}, ""},
	{"with ports", "module top;\n module i(input x); $error(\"i\"); endmodule\n module j(x); input x; $error(\"j\"); endmodule\nendmodule", nil, ""},
	{"defaults of the instance around it", "module o #(int N = 1);\n module i #(int P = N + 1); if (P == 5) $error(\"5\"); if (P == 2) begin : g\n $error(\"2\"); end endmodule\nendmodule\nmodule top; o #(4) u(); endmodule", []int{2}, ""},
	{"a parameter with no default", "module top;\n module i #(int P); $error(\"i\"); endmodule\n module j #(type T); $error(\"j\"); endmodule\nendmodule", nil, ""},
	{"a program", "module top;\n program p; $error(\"p\"); endprogram\n program q(input x); $error(\"q\"); endprogram\nendmodule", []int{2}, ""},
	{"an interface", "module top;\n interface f; $error(\"f\"); endinterface\nendmodule", nil, ""},
	{"a program in an interface", "interface f;\n program p; $error(\"p\"); endprogram\nendinterface\nmodule top; f u(); endmodule", []int{2}, ""},
	{"instantiated", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n i #(2) u();\nendmodule", nil, ""},
	{"instantiated before it is declared", "module top;\n i #(2) u();\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\nendmodule", nil, ""},
	{"instantiated in a block that is not there", "module top;\n module i; $error(\"i\"); endmodule\n if (0) begin : g i u(); end\nendmodule", nil, ""},
	{"instantiated in a nested module that has no instance", "module top;\n module i; $error(\"i\"); endmodule\n module j(input x); i u(); endmodule\nendmodule", nil, ""},
	{"instantiated in itself only", "module top;\n module i #(int P = 0); if (P < 2) i #(P + 1) u(); $error(\"i\"); endmodule\nendmodule", nil,
		"slang makes the instance, though the module is instantiated (LRM 23.4, and 23.3.1 of a top-level one)"},
	{"another of its name instantiated", "module i; endmodule\nmodule top;\n module i; $error(\"i\"); endmodule\n other u();\nendmodule\nmodule other; i u(); endmodule", []int{3}, ""},
	{"nested in one that is implicit", "module top;\n module i #(int P = 1);\n  module j; if (P == 3) $error(\"j\"); endmodule\n endmodule\n defparam i.P = 3;\nendmodule", []int{3}, ""},
	{"nested in one that has no instance", "module top;\n module i(input x);\n  module j; $error(\"j\"); endmodule\n endmodule\nendmodule", nil, ""},
	{"once in each instance", "module o #(int N = 1);\n module i; if (N == 2) $error(\"2\"); endmodule\n module j; if (N == 1) $error(\"1\"); endmodule\nendmodule\nmodule top; o #(2) a(); o #(3) b(); endmodule", []int{2}, ""},
}

func TestImplicitInstances(t *testing.T) { checkNestedRows(t, implicitRows) }

// implicitNameRows use the name of the implicit instance, which is the module's
// (LRM 23.4), in every place that takes a hierarchical name (LRM 23.6). The outer
// module and the defaults would give other types than the instance has.
var implicitNameRows = []nestedRow{
	{"defparam", "module top;\n module i #(int P = 1); if (P != 4) $error(\"P\"); endmodule\n defparam i.P = 4;\nendmodule", nil, ""},
	{"defparam from above", "module o; module i #(int P = 1); if (P != 4)\n $error(\"P\"); endmodule endmodule\nmodule top; o u(); defparam u.i.P = 4; endmodule", nil, ""},
	{"variables", "module top;\n module i #(int P = 1); int q [P]; endmodule\n defparam i.P = 4; int a [4], b [1];\n initial a = i.q;\n initial b = i.q;\n initial i.q = a;\n initial i.q = b;\n initial top.i.q = b;\nendmodule", []int{5, 7, 8}, ""},
	{"from another nested one", "module top;\n module i #(int P = 1); int q [P]; endmodule\n defparam i.P = 4;\n module j; int a [4], b [1];\n initial a = i.q;\n initial b = i.q;\n endmodule\nendmodule", []int{6}, ""},
	{"from itself", "module top; int q;\n module i #(int P = 1); int q [P], a [4], b [1];\n initial a = i.q;\n initial b = i.q;\n endmodule\n defparam i.P = 4;\nendmodule", []int{4}, ""},
	{"nothing of the name", "module top; int y;\n module i; int x; endmodule\n initial i.x = 1;\n initial i.y = 1;\n assign y = i.y;\nendmodule", []int{4, 5}, ""},
	{"not the name of an explicit instance's module", "module top;\n module i; int x; endmodule\n i u();\n initial u.x = 1;\n initial i.x = 1;\nendmodule", []int{5}, ""},
}

func TestImplicitInstanceNames(t *testing.T) { checkNestedRows(t, implicitNameRows) }

// nestedBodyRows have errors, and what is legal but would be an error with the
// names of the module around, or with the defaults of a parameter, in bodies of
// nested modules: each is an element of its own (LRM 23.4, 23.9).
var nestedBodyRows = []nestedRow{
	{"enum of the outer name", "module top; typedef enum {A} e_t; e_t q;\n module i; int q;\n assign q = 3;\n endmodule\n i u();\nendmodule", nil, ""},
	{"instance of the nested module", "module top;\n module i; sub c();\n initial c.m = 1;\n initial c.n = 1;\n endmodule\n i u();\nendmodule\nmodule sub; int m; endmodule", []int{4}, ""},
	{"defparam in a nested module", "module top;\n module i; sub u();\n defparam u.P = 2;\n endmodule\n i v();\nendmodule\nmodule sub #(int P = 1); if (P != 2) $error(\"P\"); endmodule", nil, ""},
	{"sizes of the instance", "module top;\n module i #(int P = 1); int a [P], b [3]; logic [7:0] v;\n initial a = b;\n assign v[P-1 +: P-1] = 0;\n endmodule\n i #(3) u();\nendmodule", nil, ""},
	{"sizes of one instance", "module top;\n module i #(int P = 3); int a [P], b [3]; logic [7:0] v;\n initial a = b;\n assign v[1 +: P-1] = 0;\n endmodule\n i u(); i #(1) w();\nendmodule", []int{3, 4}, ""},
	{"in a selected block", "module top;\n if (1) begin : g string s; end\n module i #(int P = 1); if (P == 2) begin : g int s; assign s = 1;\n string t; assign t = s; end endmodule\n i #(2) u();\nendmodule", []int{4}, ""},
	{"in a block that is not there", "module top;\n module i #(int P = 1); if (P == 1) begin : g string t; int s;\n assign t = s; end endmodule\n i #(2) u();\nendmodule", nil, ""},
	{"no instance, whatever the values", "module top; int s, t; logic [7:0] v;\n module i(input x); string s; logic [7:0] v;\n initial s = t;\n initial t = s;\n assign v[0 +: 0] = 0;\n initial u.x = 1;\n endmodule\nendmodule", []int{3, 4, 5, 6},
		"slang does not look into it"},
	{"no instance, with the defaults only", "module top #(int N = 1); int a [3];\n module i #(int P = 1) (input x); int b [P], c [N]; logic [7:0] v;\n initial b = a;\n initial c = a;\n assign v[0 +: P-1] = 0;\n if (P == 1) $error(\"P\");\n endmodule\nendmodule", nil, ""},
	{"no instance, a name through an unknown module", "module top;\n module i(input x); int a;\n nosuch u();\n assign a = u.y;\n endmodule\nendmodule", nil, ""},
	{"no instance, a name found where one could be", "module top;\n module i(input x); int a;\n assign a = zz.y; initial f();\n initial n.y = 1;\n endmodule\n if (0) begin : zz int y; function void f(); endfunction i u(.x(1'b0)); end\n module n(input x); int y; i u(.x(1'b0)); endmodule\nendmodule", nil, ""},
}

func TestNestedBodies(t *testing.T) { checkNestedRows(t, nestedBodyRows) }

// The tree shows the implicit instance as any other, in the place of the
// declaration, and it has no declaration of its own.
func TestImplicitInstanceNodes(t *testing.T) {
	d := mustElab(t, `module o #(int N = 1);
  module i #(int P = N); logic [P-1:0] v; module d; endmodule endmodule
  i2 u();
  module i2; endmodule
endmodule
module top; o #(2) a(); o #(3) b(); defparam b.i.P = 5; endmodule`, Options{CheckAssignments: true})
	for path, p := range map[string]string{"top.a.i": "32'sh00000002", "top.b.i": "32'sh00000005"} {
		n := d.Find(path)
		if n == nil || n.Kind != KindInstance || n.Def == nil || n.Def.Name != "i" || n.Decl != nil || n.Parent == nil {
			t.Fatalf("%s: %+v", path, n)
		}
		if got := paramStr(n, "P"); got != p {
			t.Errorf("%s.P is %s, want %s", path, got, p)
		}
		if d.Find(path+".d") == nil {
			t.Errorf("no %s.d", path)
		}
		if n.Env.Outer != n.Parent.Env {
			t.Errorf("%s does not read the instance around it", path)
		}
	}
	if d.Find("top.a.u") == nil || d.Find("top.a.i2") != nil {
		t.Errorf("i2 has an instance u, and no implicit one:\n%s", tree(d))
	}
	var names []string
	for _, c := range d.Find("top.a").Children {
		names = append(names, c.Name)
	}
	if !slices.Equal(names, []string{"i", "u"}) {
		t.Errorf("children %v, want i, u", names)
	}
}

// A bind makes an instance as an instantiation does (LRM 23.11), so the module
// it names has no implicit one there.
func TestImplicitInstanceAndBind(t *testing.T) {
	d := mustElab(t, `module o; module i; endmodule module j; endmodule endmodule
bind o i b();
module top; o a(); endmodule`, Options{})
	if d.Find("top.a.b") == nil || d.Find("top.a.i") != nil || d.Find("top.a.j") == nil {
		t.Errorf("want a.b and a.j alone:\n%s", tree(d))
	}
}

// A nested module may lead back to the one around it, and modules may be nested
// to any depth: each ends, with an error where the design would not.
func TestImplicitInstanceRecursion(t *testing.T) {
	const depth = 300
	deep := "module top; "
	for k := range depth {
		deep += fmt.Sprintf("module m%d; ", k)
	}
	deep += strings.Repeat("endmodule ", depth+1)
	for name, tc := range map[string]struct{ src, code string }{
		"ends":        {"module top; o #(3) u(); endmodule module o #(int N = 1); module i; if (N > 0) begin : g o #(N-1) v(); end endmodule endmodule", ""},
		"endless":     {"module top; o u(); endmodule module o; module i; o v(); endmodule endmodule", "recursive-instantiation"},
		"ever larger": {"module top; o u(); endmodule module o #(int N = 1); module i; o #(N+1) v(); endmodule endmodule", "instantiation-depth"},
		"deep":        {deep, "instantiation-depth"},
		"through two": {"module top; o u(); endmodule module o; module i; p v(); endmodule endmodule module p; module i; o v(); endmodule endmodule", "recursive-instantiation"},
	} {
		_, ds := elaborate(t, tc.src, Options{CheckAssignments: true, Tops: []string{"top"}})
		if tc.code == "" && len(ds) != 0 || tc.code != "" && !slices.ContainsFunc(ds, func(d diag.Diagnostic) bool { return d.Code == tc.code }) {
			t.Errorf("%s: got %d diagnostics, want %q", name, len(ds), tc.code)
		}
	}
}
