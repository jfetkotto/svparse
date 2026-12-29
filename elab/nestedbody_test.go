package elab

import (
	"fmt"
	"math/rand"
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
	{"an interface has no implicit instance", "module top;\n interface ii; int x; endinterface\n initial ii.x = 1;\nendmodule", []int{3}, ""},
	{"an interface from within, a port and a virtual interface", "module top;\n interface ii; int x; initial ii.x = 1; endinterface\n ii u();\n virtual ii v; initial v.x = 1;\n initial begin : b virtual ii ii; ii.x = 1; end\nendmodule", nil, ""},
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

// generateRows instantiate a nested module in each form of generate construct
// (LRM 27.4, 27.5): none has an implicit instance then, whether or not the block
// is there (LRM 23.4, 23.3.1), and its name leads nowhere (LRM 23.6).
var generateRows = []nestedRow{
	{"a loop with its own genvar", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n for (genvar k = 0; k < 2; k++) begin : g i #(2) u(); end\nendmodule", nil, ""},
	{"a loop with its own genvar and no begin", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n for (genvar k = 0; k < 2; k++) i #(2) u();\nendmodule", nil, ""},
	{"a loop with a genvar declared apart", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n genvar k; for (k = 0; k < 2; k++) begin : g i #(2) u(); end\nendmodule", nil, ""},
	{"a loop with a genvar declared apart and no begin", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n genvar k; for (k = 0; k < 2; k++) i #(2) u();\nendmodule", nil, ""},
	{"a loop of no iterations", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n for (genvar k = 0; k < 0; k++) begin : g i #(2) u(); end\nendmodule", nil, ""},
	{"if", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n if (1) begin : g i #(2) u(); end\nendmodule", nil, ""},
	{"if with no begin", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n if (1) i #(2) u();\nendmodule", nil, ""},
	{"if not selected", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n if (0) i #(2) u();\nendmodule", nil, ""},
	{"else", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n if (1) begin : a end else begin : b i #(2) u(); end\nendmodule", nil, ""},
	{"else if with no begin", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n if (0) begin : a end else if (1) i #(2) u();\nendmodule", nil, ""},
	{"case", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n case (1) 0: begin : a end 1: begin : b i #(2) u(); end endcase\nendmodule", nil, ""},
	{"case default with no begin", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n case (1) 0: begin : a end default: i #(2) u(); endcase\nendmodule", nil, ""},
	{"a generate region", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n generate i #(2) u(); endgenerate\nendmodule", nil, ""},
	{"a loop in a region", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n generate for (genvar k = 0; k < 2; k++) begin : g i #(2) u(); end endgenerate\nendmodule", nil, ""},
	{"a loop in a loop", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n for (genvar k = 0; k < 2; k++) for (genvar l = 0; l < 2; l++) i #(2) u();\nendmodule", nil, ""},
	{"a loop in if in a loop", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n for (genvar k = 0; k < 2; k++) if (k == 1) begin : h for (genvar l = 0; l < 2; l++) begin : g i #(2) u(); end end\nendmodule", nil, ""},
	{"case in a loop", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n for (genvar k = 0; k < 2; k++) case (k) 0: i #(2) u(); default: begin : b i #(3) v(); end endcase\nendmodule", nil, ""},
	{"if in case in a loop", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n for (genvar k = 0; k < 2; k++) begin : g case (k) 1: if (k > 0) i #(2) u(); endcase end\nendmodule", nil, ""},
	{"an instance array", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n i #(2) u[3]();\nendmodule", nil, ""},
	{"an instance array in a loop", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n for (genvar k = 0; k < 2; k++) begin : g i #(2) u[2](); end\nendmodule", nil, ""},
	{"several instances in one statement", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n i #(2) u(), v(), w[2]();\nendmodule", nil, ""},
	{"in a nested module, in a loop", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n module j; for (genvar k = 0; k < 2; k++) begin : g i #(2) u(); end endmodule\nendmodule", nil, ""},
	{"in a nested module with no instance, in a loop", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n module j(input x); for (genvar k = 0; k < 2; k++) i #(2) u(); endmodule\nendmodule", nil, ""},
	{"in a module nested in a nested one", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n module j; module h; for (genvar k = 0; k < 2; k++) if (1) i #(2) u(); endmodule endmodule\nendmodule", nil, ""},
	{"another of the name nearer", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n module j; module i; endmodule for (genvar k = 0; k < 2; k++) begin : g i u(); end endmodule\nendmodule", []int{2}, "slang takes the outer i for instantiated by its name, but u is of the nearer one (LRM 23.4)"},
	{"declared in a loop", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n for (genvar k = 0; k < 2; k++) begin : g module h #(int P = 1);\n if (P == 1) $error(\"h\"); endmodule for (genvar l = 0; l < 2; l++) h #(2) v(); end\nendmodule", []int{2}, "slang makes h too, though the block instantiates it (LRM 23.4)"},
	{"the outer parameter of each iteration", "module top;\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\n for (genvar k = 0; k < 2; k++) begin : g\n i #(k + 1) u();\n end\nendmodule", []int{2}, ""},
	{"its name is no instance", "module top;\n module i; int x; endmodule\n for (genvar k = 0; k < 2; k++) begin : g i u(); end\n initial i.x = 1;\nendmodule", []int{4}, ""},
	{"its name is no instance, no begin", "module top;\n module i; int x; endmodule\n generate for (genvar k = 0; k < 2; k++) if (1) i u(); endgenerate\n initial i.x = 1;\nendmodule", []int{4}, ""},
}

// bindRows instantiate a module by a bind directive, which is only in its targets
// (LRM 23.11): a nested module of that name is instantiated where one of them is
// in reach of it, and has its implicit instance everywhere else (LRM 23.4).
var bindRows = []nestedRow{
	{"a bind to a path leaves other modules alone", "module i; endmodule\nmodule o; endmodule\nmodule bb; module i #(int P = 1); int x; if (P == 3) $error(\"i\"); endmodule\n initial i.x = 1;\n defparam i.P = 3;\nendmodule\nbind top.q i b();\nmodule top; o q(); bb z(); endmodule", []int{3}, ""},
	{"a bind to a module leaves other modules alone", "module i; endmodule\nmodule o; endmodule\nmodule bb; module i;\n $error(\"i\"); endmodule endmodule\nbind o i b();\nmodule top; o q(); bb z(); endmodule", []int{4}, ""},
	{"a bind to a list leaves other modules alone", "module i; endmodule\nmodule o; endmodule\nmodule bb; module i;\n $error(\"i\"); endmodule endmodule\nbind o : top.q, top.r i b();\nmodule top; o q(); o r(); o s(); bb z(); endmodule", []int{4}, ""},
	{"a bind to a list reaches those listed", "module c #(int P = 1);\n if (P == 3) $error(\"3\");\n if (P == 4) $error(\"4\"); endmodule\nmodule o #(int N = 1); endmodule\nbind o : top.q, top.r c #(N) b();\nmodule top; o #(3) q(); o r(); o #(4) s(); endmodule", []int{2}, ""},
	{"the bound module is the nested one", "module o; module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule endmodule\nbind o i #(2) b();\nmodule top; o q(); endmodule", nil, "slang does not look for the bound module from the target (LRM 23.11), here and below"},
	{"in the target alone", "module o #(int N = 1); module i #(int P = 1);\n if (P == 1 && N == 1) $error(\"q\");\n if (P == 1 && N == 2) $error(\"r\"); endmodule endmodule\nbind top.q i #(2) b();\nmodule top; o q(); o #(2) r(); endmodule", []int{3}, "as above"},
	{"in the listed alone", "module o #(int N = 1); module i #(int P = 1);\n if (P == 1 && N == 1) $error(\"q\");\n if (P == 1 && N == 2) $error(\"r\"); endmodule endmodule\nbind o : top.q i #(2) b();\nmodule top; o q(); o #(2) r(); endmodule", []int{3}, "as above"},
	{"to an implicit instance", "module c; $error(\"c\"); endmodule\nmodule top; module i; endmodule endmodule\nbind top.i c b();", []int{1}, ""},
	{"from an implicit instance to the one around it", "module top;\n module j; endmodule\n module i #(int P = 1); if (P == 1) $error(\"1\"); endmodule\nendmodule\nbind top.j i #(2) b();", nil, "as above"},
	{"in a generate block", "module c; $error(\"c\"); endmodule\nmodule o; module c;\n $error(\"nested\"); endmodule endmodule\nmodule top; if (1) begin : g o q(); end endmodule\nbind top.g.q c b();", []int{3}, "as above"},
}

// nullPortRows have ports that connect to nothing (LRM 23.2.2.1), so they are not
// modules "with no ports" (LRM 23.4).
var nullPortRows = []nestedRow{
	{"connected by order", "module i(,); endmodule\nmodule top; i u(,); i v(); i w(,,);\n i x();\n i y(,,); endmodule", []int{2, 4}, ""},
	{"between others", "module i(a,,b); input a; input int b[2]; endmodule\nmodule top; logic r; int q[2];\n i u(r,,q);\n i v(q,,r);\n i w(r,,q,);\n i x(.b(q), .a(r)); endmodule", []int{4, 5}, ""},
	{"before another", "module i(,b); input int b[2]; endmodule\nmodule top; int q[2], r[3];\n i u(,q);\n i v(,r); endmodule", []int{4}, ""},
	{"null ports", "module top;\n module i(,); $error(\"i\"); endmodule\n module j(,,); $error(\"j\"); endmodule\nendmodule", nil, ""},
	{"a null port with a name", "module top;\n module i(.a()); $error(\"i\"); endmodule\n module j(.a(), ); $error(\"j\"); endmodule\nendmodule", nil, ""},
}

func TestInstantiatedInGenerate(t *testing.T)      { checkNestedRows(t, generateRows) }
func TestImplicitInstanceAndBindRows(t *testing.T) { checkNestedRows(t, bindRows) }
func TestNullPortsAreNotNone(t *testing.T)         { checkNestedRows(t, nullPortRows) }

// Each name in the list of a bind has to lead to an instance of its module (LRM
// 23.11).
func TestBindListNames(t *testing.T) {
	_, ds := elaborate(t, `module c; endmodule module m; endmodule module n; endmodule
module top; m a(); n b(); if (1) begin : g end endmodule
bind m : top.a c x();
bind m : top.a, top.b, top.g, top.no c y();
bind no : top.a c z();`, Options{})
	var got []string
	for _, d := range ds {
		got = append(got, fmt.Sprintf("%d %s", d.Range.Line+1, d.Message))
	}
	want := []string{}
	for _, w := range []string{"4 top.b", "4 top.g", "4 top.no", "5 no"} {
		want = append(want, fmt.Sprintf("%s bind target %q matches no module or instance", w[:1], w[2:]))
	}
	if slices.Sort(got); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The instances a bind makes in an implicit one, and the implicit ones in those,
// are made once each, and an endless chain of them ends.
func TestBindToImplicitInstanceEnds(t *testing.T) {
	for _, src := range []string{
		"module top; module i; endmodule endmodule module c; module i; endmodule module j; endmodule endmodule bind i c b(); bind i c d(); bind j c e();",
		"module top; o u(); endmodule module o #(int N = 1); module i; endmodule endmodule bind i o #(N + 1) b();",
		"module top; module i; module i; module i; endmodule endmodule endmodule endmodule bind i i z();",
	} {
		elaborate(t, src, Options{MaxDepth: 12, MaxInstances: 2000})
	}
	d := mustElab(t, "module top; module i; endmodule endmodule module c; endmodule bind top.i c b();", Options{})
	if d.Find("top.i.b") == nil || len(d.Find("top").Children) != 1 || len(d.Find("top.i").Children) != 1 {
		t.Errorf("want top.i.b alone:\n%s", tree(d))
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

// bindRuleRows break the rules of LRM 23.11: nothing is bound underneath an
// instance that a bind made, and the name of a bound instance clashes with no
// other in its target.
var bindRuleRows = []nestedRow{
	{"underneath, by a path", "module x; endmodule\nmodule top; module i; endmodule endmodule\nbind top.i x a();\nbind top.i.a x b();", []int{4}, ""},
	{"underneath, written first", "module x; endmodule\nmodule top; endmodule\nbind top.a x b();\nbind top x a();", []int{3}, ""},
	{"underneath, deeper", "module x; endmodule module m; endmodule\nmodule chk; m u(); endmodule\nmodule top; endmodule\nbind top chk a();\nbind top.a.u x b();", []int{5}, ""},
	{"underneath, by a module that is elsewhere too", "module x; endmodule module m; endmodule\nmodule chk; m u(); m v(); endmodule\nmodule top; m w(); endmodule\nbind top chk a();\nbind m x b();", []int{5}, ""},
	{"underneath, an implicit instance", "module x; endmodule\nmodule chk; module n; endmodule endmodule\nmodule top; endmodule\nbind top chk a();\nbind top.a.n x b();", []int{5}, ""},
	{"what a bound instance holds itself", "module x; endmodule\nmodule chk; x u(); module x; endmodule endmodule\nmodule t; endmodule\nmodule top; t a(); endmodule\nbind top chk a1();\nbind t x b();", nil, ""},
	{"a module that contains its target", "module t; endmodule\nmodule chk; t u(); endmodule\nmodule top; t a(); endmodule\nbind top.a chk c();", nil, ""},
	{"a module that contains its target, by the name of that", "module t; endmodule\nmodule chk; t u(); endmodule\nmodule top; t a(); endmodule\nbind t chk c();", []int{4}, ""},
	{"a module into itself", "module top; t a(); endmodule\nmodule t; endmodule\nbind t t c();", []int{3}, ""},
	{"a module that has no instance", "module x; endmodule module t; endmodule\nmodule top; if (0) t a(); endmodule\nbind t x c();", nil, ""},
	{"a nested module of the name", "module x; $error(\"x\"); endmodule module t; endmodule\nmodule top; t a();\n module o; module t; endmodule endmodule endmodule\nbind t x c();\nbind top.o.t x c();", []int{1}, ""},
	{"listed twice", "module x; endmodule module t; endmodule\nmodule top; t a(); t b(); endmodule\nbind t : top.a, top.b, top.a\n x c();", []int{4}, "slang reports the directive, a line above"},
	{"two directives", "module x; endmodule module t; endmodule\nmodule top; t a(); t b(); endmodule\nbind t x c();\nbind t x c[2]();", []int{4}, ""},
	{"one directive", "module x; endmodule\nmodule top; endmodule\nbind top x c(),\n c();", []int{4}, ""},
	{"a declared name", "module x; endmodule module t; int c; endmodule\nmodule top; t a(); endmodule\nbind top.a x c();", []int{3}, ""},
	{"a directive in the design twice", "module x; endmodule module t; endmodule\nmodule d;\n bind t x c(); endmodule\nmodule top; t a(); d u(); d v(); endmodule", []int{3}, ""},
	{"a directive in an implicit instance", "module top;\n module m;\n bind m m c(); endmodule\nendmodule", []int{3}, ""},
	{"a directive for the nested module of each instance", "module x; endmodule module d; module m; endmodule\n bind m x c(); endmodule\nmodule top; d u(); d v(); endmodule", nil, ""},
	{"a directive in a block that is not there", "module x; $error(\"x\"); endmodule module t; endmodule\nmodule y; $error(\"y\"); endmodule\nmodule top; t a(); if (0) bind t x c(); else bind t y c(); endmodule", []int{2}, ""},
	{"other names, other targets", "module x; endmodule module t; endmodule\nmodule top; t a(); t b(); endmodule\nbind t x c();\nbind t x d();\nbind top.a x e();\nbind top.b x e();", nil, ""},
}

func TestBindRules(t *testing.T) { checkNestedRows(t, bindRuleRows) }

// bindTargetRows are what a bind may name as its target, and bind into it (LRM
// 23.11): only an interface or a checker goes into an interface, and a nested
// module is named only where its name is visible (LRM 3.13).
var bindTargetRows = []nestedRow{
	{"a module into an interface, by name", "module chk; endmodule\ninterface m; int k; endinterface\nmodule top; m a(); m b(); endmodule\nbind m chk c();", []int{4}, ""},
	{"a module into an interface, by instance", "module chk; endmodule\ninterface m; int k; endinterface\nmodule top; m a(); m b(); endmodule\nbind top.b chk c();", []int{4}, ""},
	{"a module into an interface, by a list", "module chk; endmodule\ninterface m; int k; endinterface\nmodule top; m a(); m b(); endmodule\nbind m : top.a, top.b chk c();", []int{4}, ""},
	{"a program into an interface, by name", "program chk; endprogram\ninterface m; int k; endinterface\nmodule top; m a(); m b(); endmodule\nbind m chk c();", []int{4}, "slang accepts a program"},
	{"a program into an interface, by instance", "program chk; endprogram\ninterface m; int k; endinterface\nmodule top; m a(); m b(); endmodule\nbind top.b chk c();", []int{4}, "slang accepts a program"},
	{"a program into an interface, by a list", "program chk; endprogram\ninterface m; int k; endinterface\nmodule top; m a(); m b(); endmodule\nbind m : top.a, top.b chk c();", []int{4}, "slang accepts a program"},
	{"a interface into an interface, by name", "interface chk; endinterface\ninterface m; int k; endinterface\nmodule top; m a(); m b(); endmodule\nbind m chk c();", nil, ""},
	{"a interface into an interface, by instance", "interface chk; endinterface\ninterface m; int k; endinterface\nmodule top; m a(); m b(); endmodule\nbind top.b chk c();", nil, ""},
	{"a interface into an interface, by a list", "interface chk; endinterface\ninterface m; int k; endinterface\nmodule top; m a(); m b(); endmodule\nbind m : top.a, top.b chk c();", nil, ""},
	{"a checker into an interface, by name", "checker chk; endchecker\ninterface m; int k; endinterface\nmodule top; m a(); m b(); endmodule\nbind m chk c();", nil, ""},
	{"a checker into an interface, by instance", "checker chk; endchecker\ninterface m; int k; endinterface\nmodule top; m a(); m b(); endmodule\nbind top.b chk c();", nil, ""},
	{"a checker into an interface, by a list", "checker chk; endchecker\ninterface m; int k; endinterface\nmodule top; m a(); m b(); endmodule\nbind m : top.a, top.b chk c();", nil, ""},
	{"a module into a nested interface", "module chk; endmodule\nmodule top; interface m; endinterface m a();\nbind m chk c(); endmodule", []int{3}, ""},
	{"a checker declared in the interface", "module chk; endmodule\ninterface m; checker chk; endchecker endinterface\nmodule top; m a(); endmodule\nbind m chk c();", nil, ""},
	{"an unknown one into an interface", "interface m; endinterface\nmodule top; m a(); endmodule\nbind m\n chk c();", []int{4}, ""},
	{"a nested module from outside", "module chk(input int q); endmodule\nmodule a; module n; int k; endmodule n x(); endmodule\nmodule top; a u(); endmodule\nbind n chk c(k);", []int{4}, ""},
	{"a nested module from outside, by a list", "module chk(input int q); endmodule\nmodule a; module n; int k; endmodule n x(); endmodule\nmodule top; a u(); endmodule\nbind n : top.u.x chk c(k);", []int{4}, ""},
	{"a nested module from another", "module chk(input int q); endmodule\nmodule a; module n; int k; endmodule endmodule module b; module n; int j; endmodule endmodule\nmodule top; a u(); b w(); endmodule\nbind n chk c(k);", []int{4}, ""},
	{"a nested module by a path", "module chk(input int q); endmodule\nmodule a; module n; int k; endmodule n x(); endmodule\nmodule top; a u(); endmodule\nbind top.u.x chk c(k);", nil, ""},
	{"an implicit instance by a path", "module chk(input int q); endmodule\nmodule a; module n; int k; endmodule endmodule\nmodule top; a u(); endmodule\nbind top.u.n chk c(k);", nil, ""},
	{"a nested module where it is declared", "module chk(input int q); endmodule\nmodule a; module n; int k; endmodule n x(); bind n chk c(k); endmodule\nmodule top; a u(); endmodule\n", nil, ""},
	{"a nested module from one beside it", "module chk(input int q); endmodule\nmodule a; module n; int k; endmodule n x(); module z; bind n chk c(k); endmodule endmodule\nmodule top; a u(); endmodule\n", nil, ""},
	{"a visible nested module with no instance", "module chk(input int q); endmodule\nmodule a; module n(input i); int k; endmodule bind n chk c(k); endmodule\nmodule top; a u(); endmodule", nil, ""},
	{"a list after the name of an instance", "module m; endmodule module chk; endmodule\nmodule top; m a(); endmodule\nbind a : top.a chk c();", []int{3}, ""},
}

func TestBindTargets(t *testing.T) { checkNestedRows(t, bindTargetRows) }

// Binds that make targets for each other, and implicit instances that hold them,
// neither go on without end nor report the same thing for each step.
func TestBindGrowth(t *testing.T) {
	for _, r := range []struct {
		name, src     string
		nodes, errors int
	}{
		{"a cycle of two", "module b; endmodule module c; endmodule module top; module a; module b; endmodule endmodule module c; endmodule endmodule bind c b y(); bind b a z();", 20, 3},
		{"two cycles", "module top; module a; module b; endmodule module b2; endmodule endmodule module c; endmodule endmodule bind b a z(); bind b2 a w(); bind c b y(); bind c b2 y2();", 20, 6},
		{"each into the other", "module a; endmodule module b; endmodule module top; a x(); b y(); endmodule bind a b p(); bind b a q();", 10, 2},
		{"twice each", "module a; endmodule module b; endmodule module c; endmodule module top; a x(); b y(); c z(); endmodule bind a b p(), p2(); bind b c q(), q2(); bind c a r(), r2();", 20, 3},
		{"itself", "module top; endmodule bind top top x(), y(), z();", 10, 3},
		{"itself, with other parameters", "module top; o u(); endmodule module o #(int N = 1); endmodule bind o o #(N + 1) x(), y();", 10, 1},
		{"itself, by a list", "module o #(int N = 1); endmodule module top; o a(); o b(); endmodule bind o : top.a, top.b, top.a.x o #(N + 1) x(), y();", 10, 1},
		{"an array of itself", "module o #(int N = 1); module i; endmodule endmodule module top; o a(); endmodule bind i o #(N + 1) x[3](); bind o i y[3]();", 40, 3},
		{"through a nested module", "module top; o u(); endmodule module o; module i; o v(); endmodule module j; o v(); endmodule endmodule bind top i a(); bind top j b();", 20, 4},
		{"through a nested module that a bind names", "module top; module i; module i; module i; endmodule endmodule endmodule endmodule bind i i z();", 20, 3},
		{"ever larger", "module top; o u(); endmodule module o #(int N = 1); module i; o #(N + 1) v(); endmodule endmodule module i; endmodule bind top i a();", 60, 2},
	} {
		for _, off := range []bool{false, true} {
			d, ds := elaborate(t, r.src, Options{CheckAssignments: true, DisableSharing: off, Tops: []string{"top"}})
			if d.Count > r.nodes || len(ds) > r.errors {
				t.Errorf("%s: %d nodes and %d diagnostics, want at most %d and %d\n%.2000v", r.name, d.Count, len(ds), r.nodes, r.errors, ds)
			}
		}
	}
}

// Short designs of modules that nest, instantiate and bind each other, most of
// them illegal, have few instances and few errors.
func TestBindGrowthRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	name := func() string { return string(rune('a' + rng.Intn(4))) }
	most, worst := 0, 0
	for range 1500 {
		var b strings.Builder
		var module func(depth int)
		n := 0
		inst := func() string {
			n++
			return fmt.Sprintf("%s u%d(); ", name(), n)
		}
		module = func(depth int) {
			for range rng.Intn(3) {
				if depth < 3 && rng.Intn(2) == 0 {
					fmt.Fprintf(&b, "module %s; ", name())
					module(depth + 1)
					b.WriteString("endmodule ")
				} else if rng.Intn(3) == 0 {
					b.WriteString(inst())
				}
			}
		}
		for _, m := range []string{"a", "b", "c", "d", "top"} {
			fmt.Fprintf(&b, "module %s; ", m)
			module(0)
			b.WriteString("endmodule\n")
		}
		for range 1 + rng.Intn(6) {
			target := name()
			switch rng.Intn(5) {
			case 0:
				target = "top." + target
			case 1:
				target += " : top." + name() + ", top.u" + fmt.Sprint(1+rng.Intn(4)) + "." + name()
			}
			fmt.Fprintf(&b, "bind %s %s\n", target, inst())
		}
		d, ds := elaborate(t, b.String(), Options{})
		most, worst = max(most, d.Count), max(worst, len(ds))
		if d.Count > 100 || len(ds) > 30 {
			t.Fatalf("%d nodes and %d diagnostics from\n%s", d.Count, len(ds), b.String())
		}
	}
	t.Logf("at most %d nodes, %d diagnostics", most, worst)
}
