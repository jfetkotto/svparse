package elab

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// nestedDriverRows are variables that a nested module writes (LRM 23.4) and
// something else drives, where a generate construct (LRM 27.4, 27.5) or a bind
// directive (LRM 23.11) decides whether the module has an instance. want is the
// lines of what elaboration reports: what CheckStatements does is not in it.
var nestedDriverRows = []nestedRow{
	{"a loop of two", "module top; int v;\n module i; assign v = 1; endmodule\n for (genvar g = 0; g < 2; g++) begin : l i u(); end\n assign v = 2;\nendmodule", []int{2, 4}, "slang does not compare instances with the same parameter values"},
	{"a loop of one", "module top; int v;\n module i; assign v = 1; endmodule\n for (genvar g = 0; g < 1; g++) begin : l i u(); end\n assign v = 2;\nendmodule", []int{4}, ""},
	{"a loop of none", "module top; int v;\n module i; assign v = 1; endmodule\n for (genvar g = 0; g < 0; g++) begin : l i u(); end\n assign v = 2;\nendmodule", nil, ""},
	{"a genvar declared before the loop", "module top; int v;\n module i; assign v = 1; endmodule\n genvar g; generate for (g = 0; g < 2; g++) i u(); endgenerate\n assign v = 2;\nendmodule", []int{2, 4}, "slang does not compare instances with the same parameter values"},
	{"a selected if", "module top; int v;\n module i; assign v = 1; endmodule\n if (1) begin : l i u(); end\n assign v = 2;\nendmodule", []int{4}, ""},
	{"an if not selected", "module top; int v;\n module i; assign v = 1; endmodule\n if (0) begin : l i u(); end\n assign v = 2;\nendmodule", nil, ""},
	{"an if in an if", "module top; int v;\n module i; assign v = 1; endmodule\n if (1) if (1) i u();\n assign v = 2;\nendmodule", []int{4}, ""},
	{"an if not selected in an if", "module top; int v;\n module i; assign v = 1; endmodule\n if (1) if (0) i u();\n assign v = 2;\nendmodule", nil, ""},
	{"a selected case item", "module top; int v;\n module i; assign v = 1; endmodule\n case (2) 1: assign v = 3; 2: i u(); endcase\n assign v = 2;\nendmodule", []int{4}, ""},
	{"a case item not selected", "module top; int v;\n module i; assign v = 1; endmodule\n case (3) 1: assign v = 3; 2: i u(); endcase\n assign v = 2;\nendmodule", nil, ""},
	{"off by an override", "module o #(int P = 1); int v;\n module i; assign v = 1; endmodule\n if (P) begin : l i u(); end\n assign v = 2;\nendmodule\nmodule top; o #(0) a(); endmodule", nil, ""},
	{"on by an override", "module o #(int P = 0); int v;\n module i; assign v = 1; endmodule\n if (P) begin : l i u(); end\n assign v = 2;\nendmodule\nmodule top; o #(1) a(); endmodule", []int{4}, ""},
	{"on by a defparam", "module o #(int P = 0); int v;\n module i; assign v = 1; endmodule\n if (P) begin : l i u(); end\n assign v = 2;\nendmodule\nmodule top; o a(); defparam a.P = 1; endmodule", []int{4}, ""},
	{"on in one instance and off in another", "module o #(int P = 0); int v;\n module i; assign v = 1; endmodule\n if (P) begin : l i u(); end\n assign v = 2;\nendmodule\nmodule top; o #(0) a(); o #(1) b(); o #(1) c(); endmodule", []int{4}, ""},
	{"opposite branches", "module o #(int P = 1); int v;\n module i; assign v = 1; endmodule\n module j; assign v = 2; endmodule\n if (P) begin : l i u(); end else begin : m j u(); end\nendmodule\nmodule top; o #(0) a(); o #(1) b(); endmodule", nil, ""},
	{"two nested modules", "module top; int v;\n module i; assign v = 1; endmodule\n module j; assign v = 2; endmodule\n if (1) begin : l i u(); end\n for (genvar g = 0; g < 1; g++) begin : m j u(); end\nendmodule", []int{3}, ""},
	{"the module that would drive has no instance", "module o; int v;\n module i; assign v = 1; endmodule\n if (1) i u();\n assign v = 2;\nendmodule\nmodule top; if (0) o a(); endmodule", nil, ""},
	{"ignored for its ports", "module top; int v;\n module i(input a); assign v = a; endmodule\n assign v = 2;\nendmodule", nil, ""},
	{"instantiated in one that is ignored", "module top; int v;\n module i(input a); assign v = a; endmodule\n module j(input a); i u(a); endmodule\n assign v = 2;\nendmodule", nil, ""},
	{"nested in a nested one", "module top; int v;\n module i; module k; assign v = 1; endmodule if (1) begin : z k q(); end endmodule\n if (1) begin : l i u(); end\n assign v = 2;\nendmodule", []int{4}, ""},
	{"nested in a nested one, not selected", "module top; int v;\n module i; module k; assign v = 1; endmodule if (0) begin : z k q(); end endmodule\n if (1) begin : l i u(); end\n assign v = 2;\nendmodule", nil, ""},
	{"an implicit instance in one that is instantiated in a block", "module top; int v;\n module i; module k; assign v = 1; endmodule endmodule\n if (1) begin : l i u(); end\n assign v = 2;\nendmodule", []int{4}, ""},
	{"a block inside, on by an override", "module top; int v;\n module i #(int P = 0); if (P) assign v = 1; endmodule\n if (1) i #(1) u();\n assign v = 2;\nendmodule", []int{4}, ""},
	{"a block inside, off by an override", "module top; int v;\n module i #(int P = 1); if (P) assign v = 1; endmodule\n if (1) i #(0) u();\n assign v = 2;\nendmodule", nil, ""},
	{"another iteration's variable", "module top;\n module i(output int o); assign o = 1; endmodule\n for (genvar g = 0; g < 2; g++) begin : l int v;\n  if (g == 1) i u(v); else assign v = 2;\n end\nendmodule", nil, ""},
	{"an array of instances", "module top; int v;\n module i; assign v = 1; endmodule\n if (1) i u [2] ();\n assign v = 2;\nendmodule", []int{2, 4}, "slang does not compare instances with the same parameter values"},
	{"two in the nested module, and one outside", "module top; int v;\n module i; assign v = 1;\n assign v = 2; endmodule\n if (1) i u();\n assign v = 3;\nendmodule", []int{3, 5}, ""},
	{"placed for certain", "module top; int v;\n module i; assign v = 1; endmodule\n i u();\n assign v = 2;\nendmodule", nil, "CheckStatements reports it"},
	{"one that CheckStatements misses beside it", "module top; int v;\n module i; assign v = 1; endmodule\n if (1) begin : a assign v = 3; end\n if (1) i u();\n assign v = 2;\nendmodule", []int{3, 5}, ""},

	{"an index by an override", "module o #(int N = 0); logic [3:0] v;\n module i; assign v[N] = 1; endmodule\n if (1) begin : l i u(); end\n assign v[0] = 1;\nendmodule\nmodule top; o #(2) a(); endmodule", nil, ""},
	{"indexes by a genvar", "module top; logic [7:0] e;\n module i #(int N = 0); assign e[N] = 1; endmodule\n for (genvar g = 1; g < 4; g++) begin : l i #(g) u(); end\n assign e[0] = 1;\nendmodule", nil, ""},
	{"a part-select by an override", "module top; logic [7:0] e;\n module i #(int N = 8); assign e[N-1:2] = 1; endmodule\n if (1) i #(4) u();\n assign e[7:4] = 1;\nendmodule", nil, ""},
	{"parts that do not overlap", "module top; logic [3:0] v;\n module i; assign v[1:0] = 1; endmodule\n if (1) i u();\n assign v[3:2] = 1;\nendmodule", nil, ""},
	{"parts that overlap", "module top; logic [3:0] v; localparam L = 2;\n module i; assign v[L:0] = 1; endmodule\n if (1) i u();\n assign v[3:2] = 1;\nendmodule", []int{4}, ""},

	{"always_comb", "module top; int v, w;\n module i; always_comb v = w; endmodule\n if (1) i u();\n always_comb v = w + 1;\nendmodule", []int{4}, ""},
	{"always_ff", "module top; int v; logic c;\n module i; always_ff @(posedge c) v <= 1; endmodule\n if (1) i u();\n always_ff @(posedge c) v <= 2;\nendmodule", []int{4}, ""},
	{"always_latch", "module top; int v; logic c;\n module i; always_latch if (c) v = 1; endmodule\n if (1) i u();\n always_latch if (!c) v = 2;\nendmodule", []int{4}, ""},
	{"initial and always_comb", "module top; int v, w;\n module i; initial v++; endmodule\n if (1) i u();\n always_comb v = w;\nendmodule", []int{4}, ""},
	{"initial and initial", "module top; int v;\n module i; initial v = 1; endmodule\n if (1) i u();\n initial v = 2;\nendmodule", nil, ""},
	{"an output port", "module d(output int o); assign o = 1; endmodule\nmodule top; int v;\n module i; d x(.o(v)); endmodule\n if (1) i u();\n assign v = 2;\nendmodule", []int{5}, ""},
	{"an output port by .*", "module d(output int o); assign o = 1; endmodule\nmodule top; int o;\n module i; d x(.*); endmodule\n if (1) i u();\n assign o = 2;\nendmodule", []int{5}, ""},
	{"an inout port of a uwire net", "module d(inout wire o); assign o = 1; endmodule\nmodule top; uwire v;\n module i; d x(.o(v)); endmodule\n if (1) i u();\n assign v = 1;\nendmodule", []int{5}, ""},
	{"an output port of a nested module", "module top; int v;\n module d(output int o); assign o = 1; endmodule\n module i; d x(.o(v)); endmodule\n if (1) i u();\n assign v = 2;\nendmodule", []int{5}, ""},
	{"a function", "module top; int v, w;\n function void f(); v = 1; endfunction\n module i; always_comb begin f(); w = 1; end endmodule\n if (1) i u();\n assign v = 2;\nendmodule", []int{5}, "slang reports the call too"},
	{"the result of a static function", "module top; logic a, b;\n function static logic f(input logic x); f = x; endfunction\n module i; always_comb a = f(1); endmodule\n if (1) i u();\n always_comb b = f(0);\nendmodule", []int{5}, ""},
	{"$readmemh", "module top; logic [7:0] v [4]; logic c;\n module i; initial $readmemh(\"f\", v); endmodule\n if (1) i u();\n always_ff @(posedge c) v[1] <= 1;\nendmodule", []int{4}, ""},
	{"a uwire net", "module top; uwire v;\n module i; assign v = 1; endmodule\n if (1) i u();\n assign v = 1;\nendmodule", []int{4}, ""},
	{"a wire net", "module top; wire v;\n module i; assign v = 1; endmodule\n if (1) i u();\n assign v = 1;\nendmodule", nil, ""},
	{"a nested program", "module top; int v;\n program i; initial v = 1; endprogram\n if (1) i u();\n assign v = 2;\nendmodule", []int{4}, ""},
	{"a nested interface", "module top; int v;\n interface i; assign v = 1; endinterface\n if (1) i u();\n assign v = 2;\nendmodule", []int{4}, ""},

	{"a variable outside every module", "int v;\nmodule b; assign v = 2; endmodule\nmodule top; b x();\n module i; assign v = 1; endmodule\n if (1) i u();\nendmodule", []int{4}, ""},
	{"a variable outside every module, not selected", "int v;\nmodule b; assign v = 2; endmodule\nmodule top; b x();\n module i; assign v = 1; endmodule\n if (0) i u();\nendmodule", nil, ""},
	{"a package's variable", "package p; int v; endpackage\nmodule top; import p::*;\n module i; assign v = 1; endmodule\n if (1) i u();\n assign v = 2;\nendmodule", []int{5}, ""},

	// A bound instance is as one written at the end of the target (LRM 23.11).
	{"bound", "module top; int v;\n module i; assign v = 1; endmodule\n assign v = 2;\nendmodule\nbind top i u();", []int{3}, "slang does not look for the module in the target"},
	{"bound, and nothing else drives", "module top; int v;\n module i; assign v = 1; endmodule\nendmodule\nbind top i u();", nil, "slang does not look for the module in the target"},
	{"bound to one of two instances", "module o; int v;\n module i(input a); assign v = a; endmodule\n assign v = 2;\nendmodule\nmodule top; o a(); o b(); endmodule\nbind top.a i u(1'b1);", []int{3}, ""},
	{"bound to a module that has no instance", "module o; int v;\n module i(input a); assign v = a; endmodule\n assign v = 2;\nendmodule\nmodule top; if (0) o a(); endmodule\nbind o i u(1'b1);", nil, ""},
}

func TestDriversOfNestedModules(t *testing.T) { checkNestedRows(t, nestedDriverRows) }

// TestDriversOfNestedModulesReported looks at one diagnostic whole: at the later
// write, with the clauses of the two kinds and the place of the other.
func TestDriversOfNestedModulesReported(t *testing.T) {
	_, ds := elaborate(t, "module top; int v, w;\n module i; always_comb v = w; endmodule\n if (1) i u();\n assign v = 2;\nendmodule", Options{})
	if len(ds) != 1 {
		t.Fatalf("%d diagnostics, want 1: %v", len(ds), ds)
	}
	d := ds[0]
	if d.Code != diag.CodeMultipleDrivers || d.Severity != diag.Error || d.Clause != "6.5, 10.3.2, 9.2.2.2" || d.Range.Line != 3 || len(d.Related) != 1 || d.Related[0].Range.Line != 1 {
		t.Errorf("got %+v", d)
	}
}

// TestDriversOfNestedModulesAfterEdits adds, removes and moves the instance and
// the driver around it. What is found with the last design must be what is found
// from nothing.
func TestDriversOfNestedModulesAfterEdits(t *testing.T) {
	o := func(decls, inst, drive string) string {
		return "module o #(int P = 0); int v;\n module i; assign v = 1; endmodule\n" + decls + "\n" + inst + "\n" + drive + "\nendmodule\n"
	}
	const other = "module o2 #(int P = 0); int v;\n module i; assign v = 1; endmodule\n if (P) i u();\n assign v = 2;\nendmodule\n"
	steps := []struct {
		file, text string
		want       int
	}{
		{"o.sv", o("", "if (P) i u();", "assign v = 2;"), 1},
		{"o.sv", o("", "", "assign v = 2;"), 0}, // implicit: CheckStatements reports it
		{"o.sv", o("", "if (P) i u();", "assign v = 2;"), 1},
		{"o.sv", o("", "if (P) i u();", ""), 0},
		{"o.sv", o("assign v = 2;", "if (P) i u();", ""), 1},
		{"o.sv", o("assign v = 2;", "if (!P) i u();", ""), 1},
		{"o.sv", o("assign v = 2;", "if (P > 1) i u();", ""), 0},
		{"o.sv", o("assign v = 2;", "if (!P) i u(); else if (P == 1) begin i w(); end", ""), 1},
		{"top.sv", "module top; o #(0) a(); o #(2) b(); endmodule\n", 1},
		{"top.sv", "module top; o #(2) a(); o #(1) b(); endmodule\n", 1},
		{"top.sv", "module top; o #(2) a(); endmodule\n", 0},
		{"p.sv", other, 0},
		{"top.sv", "module top; o #(2) a(); o2 #(1) b(); endmodule\n", 1},
		{"p.sv", strings.Replace(other, "= 2;", "= 3; logic z;", 1), 1},
		{"b.sv", "module bb; endmodule\nbind o2 bb x();\n", 1},
		{"b.sv", "", 1},
		{"p.sv", strings.Replace(other, "if (P)", "if (!P)", 1), 0},
		{"p.sv", "module o2 #(int P = 0); endmodule\n", 0},
	}
	ed := newEditor(map[string]string{"top.sv": "module top; o #(0) a(); o #(1) b(); endmodule\n", "z.sv": "module z; endmodule\n"})
	for n, s := range steps {
		ed.srcs[s.file] = s.text
		inc, ids, scr, sds := ed.elaborate(Options{CheckAssignments: true})
		if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
			t.Errorf("step %d: incremental elaboration differs from scratch:\n%s", n, firstDifference(b, a))
		}
		got := 0
		for _, d := range sds {
			if d.Code == diag.CodeMultipleDrivers {
				got++
			}
		}
		if got != s.want {
			t.Errorf("step %d: %d conflicts, want %d: %v", n, got, s.want, sds)
		}
	}
}

// countdown is a context that is cancelled once it was asked n times.
type countdown struct {
	context.Context
	n int
}

func (c *countdown) Err() error {
	if c.n--; c.n < 0 {
		return context.Canceled
	}
	return nil
}

// TestDriversOfNestedModulesCancelled stops an elaboration at each point: it
// ends, and reports no conflict that the whole one does not.
func TestDriversOfNestedModulesCancelled(t *testing.T) {
	const src = "int w;\nmodule o #(int P = 0); int v;\n module i; assign v = 1; assign w = 1; endmodule\n if (P) i u();\n assign v = 2;\nendmodule\nmodule top; o #(0) a(); o #(1) b(); assign w = 2; endmodule"
	found := func(n int) []string {
		_, ds := Elaborate(&countdown{context.Background(), n}, compile(t, map[string]string{"t.sv": src}), Options{})
		var out []string
		for _, d := range ds {
			if d.Code == diag.CodeMultipleDrivers {
				out = append(out, fmt.Sprint(d.Range))
			}
		}
		return out
	}
	all := found(1 << 30)
	if len(all) != 2 {
		t.Fatalf("%d conflicts, want 2: %v", len(all), all)
	}
	stopped := 0
	for n := 0; ; n++ {
		some := found(n)
		if slices.Equal(some, all) {
			break
		}
		for _, s := range some {
			if !slices.Contains(all, s) {
				t.Errorf("stopped after %d: %s is reported, not without stopping", n, s)
			}
		}
		stopped++
	}
	if stopped < 5 {
		t.Errorf("stopped at %d points only", stopped)
	}
}

// valueDriverRows are variables with two drivers that conflict, or do not, by the
// parameters and genvars of an instance (LRM 23.10, 27.4) and by which generate
// blocks it has (LRM 27.5). want is as in nestedDriverRows.
var valueDriverRows = []nestedRow{
	{"an index apart by an override", "module m #(int N = 0); logic [3:0] e;\n assign e[0] = 1;\n assign e[N] = 1;\nendmodule\nmodule top; m #(2) u(); endmodule", nil, ""},
	{"an index alike by an override", "module m #(int N = 2); logic [3:0] e;\n assign e[0] = 1;\n assign e[N] = 1;\nendmodule\nmodule top; m #(0) u(); endmodule", []int{3}, ""},
	{"an index alike by default, at the top", "module top #(int N = 0); logic [3:0] e;\n assign e[0] = 1;\n assign e[N] = 1;\nendmodule", []int{3}, ""},
	{"alike by a defparam", "module m #(int N = 2); logic [3:0] e;\n assign e[0] = 1;\n assign e[N] = 1;\nendmodule\nmodule top; m u(); defparam u.N = 0; endmodule", []int{3}, ""},
	{"alike in two of three instances, once", "module m #(int N = 2); logic [3:0] e;\n assign e[0] = 1;\n assign e[N] = 1;\nendmodule\nmodule top; m #(0) a(); m #(0) b(); m c(); endmodule", []int{3}, ""},
	{"a localparam of a parameter", "module m #(int N = 2); localparam L = N - 1; logic [3:0] e;\n assign e[0] = 1;\n assign e[L] = 1;\nendmodule\nmodule top; m #(1) u(); endmodule", []int{3}, ""},
	{"a constant function of a parameter", "module m #(int N = 2); logic [3:0] e; function automatic int f(int x); return x + 1; endfunction\n assign e[1] = 1;\n assign e[f(N)] = 1;\nendmodule\nmodule top; m #(0) a(); m #(1) b(); endmodule", []int{3}, ""},
	{"the size of a type parameter", "module m #(type T = logic); logic [3:0] e;\n assign e[1] = 1;\n assign e[$bits(T) - 1] = 1;\nendmodule\nmodule top; m #(logic [1:0]) u(); endmodule", []int{3}, ""},
	{"part-selects apart", "module m #(int N = 8); logic [7:0] e;\n assign e[N-1:0] = 1;\n assign e[7:4] = 1;\nendmodule\nmodule top; m #(4) u(); endmodule", nil, ""},
	{"part-selects that overlap", "module m #(int N = 4); logic [7:0] e;\n assign e[N-1:0] = 1;\n assign e[7:4] = 1;\nendmodule\nmodule top; m #(5) u(); endmodule", []int{3}, ""},
	{"an indexed part-select by its width", "module m #(int W = 4); logic [7:0] e;\n assign e[0+:W] = 1;\n assign e[7-:4] = 1;\nendmodule\nmodule top; m a(); m #(5) b(); endmodule", []int{3}, ""},
	{"two dimensions", "module m #(int N = 0); logic [3:0] e [4];\n assign e[1][N] = 1;\n assign e[1][2] = 1;\n assign e[2][2] = 1;\nendmodule\nmodule top; m #(2) u(); endmodule", []int{3}, ""},
	{"a member's element", "module m #(int N = 0); struct { logic [3:0] a, b; } e;\n assign e.a[N] = 1;\n assign e.a[2] = 1;\n assign e.b[2] = 1;\nendmodule\nmodule top; m #(2) u(); endmodule", []int{3}, ""},
	{"an index that varies covers every element", "module m #(int N = 1); logic [3:0] e; int k; logic c;\n if (N) always_ff @(posedge c) e[k] <= 1;\n if (N) assign e[3] = 1;\nendmodule\nmodule top; m u(); endmodule", []int{3}, ""},

	{"a block not selected", "module m #(int N = 0); logic e;\n assign e = 1;\n if (N) assign e = 0;\nendmodule\nmodule top; m u(); endmodule", nil, ""},
	{"a block selected by an override", "module m #(int N = 0); logic e;\n assign e = 1;\n if (N) assign e = 0;\nendmodule\nmodule top; m #(1) u(); endmodule", []int{3}, ""},
	{"an else", "module m #(int N = 1); logic e;\n assign e = 1;\n if (N) ; else assign e = 0;\nendmodule\nmodule top; m a(); m #(0) u(); endmodule", []int{3}, ""},
	{"two blocks of two ifs", "module m #(int N = 1); logic e;\n if (N > 0) assign e = 1;\n if (N > 1) assign e = 0;\nendmodule\nmodule top; m a(); m #(2) u(); endmodule", []int{3}, ""},
	{"two in one block", "module m #(int N = 0); logic e;\n if (N) begin assign e = 1;\n assign e = 0; end\nendmodule\nmodule top; m a(); m #(2) u(); endmodule", []int{3}, ""},
	{"two in one block that is not there", "module m #(int N = 0); logic e;\n if (N) begin assign e = 1;\n assign e = 0; end\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"a case item", "module m #(int N = 0); logic e;\n assign e = 1;\n case (N) 1, 2: assign e = 0; default: ; endcase\nendmodule\nmodule top; m a(); m #(2) u(); endmodule", []int{3}, ""},

	{"a loop that reaches the element", "module m #(int N = 2); logic [7:0] e;\n for (genvar g = 0; g < N; g++) assign e[g] = 1;\n assign e[3] = 1;\nendmodule\nmodule top; m a(); m #(4) b(); endmodule", []int{3}, ""},
	{"a loop that does not", "module m #(int N = 4); logic [7:0] e;\n for (genvar g = 0; g < N; g++) assign e[g] = 1;\n assign e[3] = 1;\nendmodule\nmodule top; m #(3) a(); endmodule", nil, ""},
	{"iterations that write the whole", "module m #(int N = 1); logic e;\n for (genvar g = 0; g < N; g++) assign e = 1;\nendmodule\nmodule top; m a(); m #(2) b(); endmodule", []int{2}, ""},
	{"iterations that overlap", "module m #(int W = 2); logic [7:0] e;\n for (genvar g = 0; g < 2; g++) assign e[g*2+:W] = 1;\nendmodule\nmodule top; m a(); m #(3) b(); endmodule", []int{2}, ""},
	{"a loop body and the module", "module top; logic [3:0] e;\n for (genvar g = 0; g < 4; g++) assign e[g] = 1;\n always_comb e[1] = 0;\nendmodule", []int{3}, ""},
	{"a variable of each iteration", "module m #(int N = 1);\n for (genvar g = 0; g < 2; g++) begin logic [3:0] e; assign e[0] = 1;\n assign e[g+N] = 1; end\nendmodule\nmodule top; m a(); m #(0) b(); endmodule", []int{3}, ""},
	{"a procedural loop to a parameter", "module m #(int N = 2); logic [7:0] e;\n always_comb for (int i = 0; i < N; i++) e[i] = 1;\n assign e[2] = 1;\nendmodule\nmodule top; m a(); m #(3) b(); endmodule", []int{3}, ""},

	{"an always_ff and an initial", "module m #(int N = 1); logic [3:0] e; logic c;\n always_ff @(posedge c) e[N] <= 1;\n initial e[0] = 1;\nendmodule\nmodule top; m a(); m #(0) b(); endmodule", []int{3}, "slang reports the always_ff"},
	{"an always and an initial", "module m #(int N = 0); logic [3:0] e; logic c;\n always @(posedge c) e[N] <= 1;\n initial e[0] = 1;\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"an always_latch and an output port", "module d(output logic o); assign o = 1; endmodule\nmodule m #(int N = 1); logic [3:0] e; logic c;\n always_latch if (c) e[N] = 1;\n d u(.o(e[0]));\nendmodule\nmodule top; m a(); m #(0) b(); endmodule", []int{4}, ""},
	{"a uwire net", "module m #(int N = 1); uwire [3:0] e;\n assign e[N] = 1;\n assign e[0] = 1;\nendmodule\nmodule top; m a(); m #(0) b(); endmodule", []int{3}, ""},
	{"a function's write", "module m #(int N = 1); logic [3:0] e; function void f(); e[N] = 1; endfunction\n assign e[0] = 1;\n always_comb f();\nendmodule\nmodule top; m a(); m #(0) b(); endmodule", []int{3}, "slang reports it in the function"},
	{"an element of a concatenation", "module m #(int N = 1); logic [3:0] e; logic x;\n assign {x, e[N]} = 1;\n assign e[0] = 1;\nendmodule\nmodule top; m a(); m #(0) b(); endmodule", []int{3}, ""},

	{"a parameter of an interface port", "interface I #(int W = 1); endinterface\nmodule m(I p); logic [3:0] e;\n assign e[0] = 1;\n assign e[p.W] = 1;\nendmodule\nmodule top; I i(), j(); I #(0) k(); m a(i); m b(k); endmodule", []int{4}, ""},
	{"a parameter of an interface port, apart", "interface I #(int W = 0); endinterface\nmodule m(I p); logic [3:0] e;\n assign e[0] = 1;\n assign e[p.W] = 1;\nendmodule\nmodule top; I #(1) i(); m a(i); endmodule", nil, ""},
	{"a variable of a generic interface port", "interface I; int k; endinterface\nmodule m(interface p); logic [3:0] e;\n always_comb e[p.k] = 1;\n assign e[2] = 1;\nendmodule\nmodule top; I i(); m a(i); endmodule", []int{4}, ""},
	{"a parameter of a generic interface port", "interface I #(int W = 2); endinterface\nmodule m(interface p); logic [3:0] e;\n always_comb e[p.W] = 1;\n assign e[2] = 1;\nendmodule\nmodule top; I #(1) i(); I j(); m a(i); m b(j); endmodule", []int{4}, ""},

	// In an always_comb, always_latch or always_ff an assignment counts whether it
	// is run or not (LRM 9.2.2.2.2, 9.2.2.4), so there is nothing left to
	// elaboration.
	{"never run in an always_comb: if", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always_comb if (N) e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"never run in an always_comb: else", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always_comb if (!N) ; else e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"never run in an always_comb: case", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always_comb case (N) 1: e = 0; default: ; endcase\nendmodule\nmodule top; m a(); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"never run in an always_comb: for", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always_comb for (int i = 0; i < N; i++) e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"never run in an always_comb: while", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always_comb while (N) e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"never run in an always_latch: if", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always_latch if (N) e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"never run in an always_ff: if", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always_ff @(posedge k) if (N) e <= 0;\nendmodule\nmodule top; m a(); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"never run in an always_ff: else", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always_ff @(posedge k) if (!N) ; else e <= 0;\nendmodule\nmodule top; m a(); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"never run in an always_ff: case", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always_ff @(posedge k) case (N) 1: e <= 0; default: ; endcase\nendmodule\nmodule top; m a(); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"never run in an always_ff: for", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always_ff @(posedge k) for (int i = 0; i < N; i++) e <= 0;\nendmodule\nmodule top; m a(); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"never run in an always_ff: while", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always_ff @(posedge k) while (N) e <= 0;\nendmodule\nmodule top; m a(); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"never run in a function an always_comb calls", "module m #(int N = 0); logic e; function void f(); if (N) e = 0; endfunction\n assign e = 1;\n always_comb f();\nendmodule\nmodule top; m a(); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"a loop that has no index value", "module m #(int N = 0)(input logic c); logic [3:0] e;\n assign e[3] = 1;\n always_comb for (int i = 0; i < N; i++) e[i] = c;\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"in two blocks for two values", "module m #(int N = 0)(input logic c, k); logic e;\n if (N) always_ff @(posedge k) e <= c;\n if (!N) always_ff @(posedge k) e <= !c;\nendmodule\nmodule top; m a(); m #(1) b(); endmodule", nil, ""},

	// In an initial or a plain always procedure one that is never run does not.
	{"never run in an initial: if", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n initial if (N) e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"run in one instance in an initial: if", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n initial if (N) e = 0;\nendmodule\nmodule top; m a(); m #(1) b(); endmodule", []int{3}, ""},
	{"never run in an initial: else", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n initial if (!N) ; else e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"run in one instance in an initial: else", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n initial if (!N) ; else e = 0;\nendmodule\nmodule top; m a(); m #(1) b(); endmodule", []int{3}, ""},
	{"never run in an initial: case", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n initial case (N) 1: e = 0; default: ; endcase\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"run in one instance in an initial: case", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n initial case (N) 1: e = 0; default: ; endcase\nendmodule\nmodule top; m a(); m #(1) b(); endmodule", []int{3}, ""},
	{"never run in an initial: for", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n initial for (int i = 0; i < N; i++) e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"run in one instance in an initial: for", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n initial for (int i = 0; i < N; i++) e = 0;\nendmodule\nmodule top; m a(); m #(1) b(); endmodule", []int{3}, ""},
	{"never run in an initial: while", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n initial while (N) e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"run in one instance in an initial: while", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n initial while (N) e = 0;\nendmodule\nmodule top; m a(); m #(1) b(); endmodule", []int{3}, ""},
	{"never run in an always: if", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always @(posedge k) if (N) e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"run in one instance in an always: if", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always @(posedge k) if (N) e = 0;\nendmodule\nmodule top; m a(); m #(1) b(); endmodule", []int{3}, ""},
	{"never run in an always: else", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always @(posedge k) if (!N) ; else e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"run in one instance in an always: else", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always @(posedge k) if (!N) ; else e = 0;\nendmodule\nmodule top; m a(); m #(1) b(); endmodule", []int{3}, ""},
	{"never run in an always: case", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always @(posedge k) case (N) 1: e = 0; default: ; endcase\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"run in one instance in an always: case", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always @(posedge k) case (N) 1: e = 0; default: ; endcase\nendmodule\nmodule top; m a(); m #(1) b(); endmodule", []int{3}, ""},
	{"never run in an always: for", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always @(posedge k) for (int i = 0; i < N; i++) e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"run in one instance in an always: for", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always @(posedge k) for (int i = 0; i < N; i++) e = 0;\nendmodule\nmodule top; m a(); m #(1) b(); endmodule", []int{3}, ""},
	{"never run in an always: while", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always @(posedge k) while (N) e = 0;\nendmodule\nmodule top; m a(); endmodule", nil, ""},
	{"run in one instance in an always: while", "module m #(int N = 0)(input logic c, k); logic e;\n assign e = 1;\n always @(posedge k) while (N) e = 0;\nendmodule\nmodule top; m a(); m #(1) b(); endmodule", []int{3}, ""},
	{"a memory not loaded", "module m #(int N = 0)(input logic c, k); logic [3:0] e [4];\n always_ff @(posedge k) e[0] <= c;\n initial if (N) $readmemh(\"x\", e);\nendmodule\nmodule top; m #(0) a(); endmodule", nil, ""},
	{"a memory loaded", "module m #(int N = 0)(input logic c, k); logic [3:0] e [4];\n always_ff @(posedge k) e[0] <= c;\n initial if (N) $readmemh(\"x\", e);\nendmodule\nmodule top; m #(1) a(); endmodule", []int{3}, "slang reports the always_ff"},

	{"in a module that has no instance", "module m #(int N = 0); logic e;\n assign e = 1;\n if (N == 0) assign e = 0;\nendmodule\nmodule top; if (0) m a(); endmodule", nil, ""},
	{"for any values", "module m #(int N = 0); logic [3:0] e;\n assign e[1] = 1;\n assign e[1] = 0;\n assign e[N] = 0;\nendmodule\nmodule top; m a(); m #(1) b(); endmodule", []int{4}, "CheckStatements reports the other"},
	{"a package's variable from two instances", "package p; int v; endpackage\nmodule m; import p::*;\n assign v = 1;\nendmodule\nmodule top; m a(); m b(); endmodule", []int{3}, "slang does not compare instances with the same parameter values"},
	{"a package's variable from a module that has no instance", "package p; int v; endpackage\nmodule m; import p::*; assign v = 1; endmodule\nmodule top; import p::*; assign v = 2; if (0) m a(); endmodule", nil, ""},
}

// functionDriverRows are calls of one function by the processes of several
// instances or generate blocks. The result and the variables of a static function
// are "shared across all uses of the function" (LRM 13.4.2), and are declared once
// for each of what declares the function.
var functionDriverRows = []nestedRow{
	{"of a package", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m; import p::*; int a, b;\n always_comb b = f(a);\nendmodule\nmodule top; m x(); m y(); endmodule", []int{3}, "slang does not compare instances with the same parameter values"},
	{"of a package, by its scope", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m; int a, b;\n always_comb b = p::f(a);\nendmodule\nmodule top; m x(); m y(); endmodule", []int{3}, "slang does not compare instances with the same parameter values"},
	{"of a package, by instances that differ", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0); import p::*; int a, b;\n always_comb b = f(a);\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", []int{3}, ""},
	{"of $unit", "function int f(int a); f = a; endfunction\nmodule m; int a, b;\n always_comb b = f(a);\nendmodule\nmodule top; m x(); m y(); endmodule", []int{3}, "slang does not compare instances with the same parameter values"},
	{"of $unit, by its scope", "function int f(int a); f = a; endfunction\nmodule m #(int N = 0); int a, b;\n always_comb b = $unit::f(a);\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", []int{3}, ""},
	{"a local variable", "package p; function int f(int a); int t; t = a; return t; endfunction endpackage\nmodule m #(int N = 0); import p::*; int a, b;\n always_comb b = f(a);\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", []int{3}, ""},
	{"a static variable of an automatic function", "package p; function automatic int f(int a); static int t; t = a; return t; endfunction endpackage\nmodule m #(int N = 0); import p::*; int a, b;\n always_comb b = f(a);\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", []int{3}, ""},
	{"a member of the result", "package p; typedef struct packed { logic r, s; } st; function st f(int a); f.r = a[0]; f.s = 1; endfunction endpackage\nmodule m #(int N = 0); import p::*; int a; st b;\n always_comb b = f(a);\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", []int{3}, ""},
	{"of the module around two instances", "module top; int a; function int f(int a); f = a; endfunction\n module i; int b;\n always_comb b = f(a);\n endmodule\n i x(); i y();\nendmodule", []int{3}, "slang does not compare instances with the same parameter values"},
	{"of the module around a generate block", "module top; int a, b [2]; function int f(int a); f = a; endfunction\n for (genvar g = 0; g < 2; g++)\n always_comb b[g] = f(a);\nendmodule", []int{3}, ""},
	{"twice in a module of two instances, once", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m; import p::*; int a, b, c;\n always_comb b = f(a);\n always_comb c = f(a);\nendmodule\nmodule top; m x(); m y(); endmodule", nil, "CheckStatements reports it"},
	{"by a function of a package", "package p; function int g(int a); g = a; endfunction function int f(int a); return g(a); endfunction endpackage\nmodule m #(int N = 0); int a, b;\n always_comb b = p::f(a);\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", []int{3}, ""},

	{"by a function of a function, in blocks for two values", "module m #(int N = 0); int a, v; function void g(); v = 1; endfunction function void f(); g(); endfunction\n if (N) always_comb f();\n if (!N) always_comb f();\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", nil, ""},

	{"an automatic one", "package p; function automatic int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0); import p::*; int a, b;\n always_comb b = f(a);\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", nil, ""},
	{"of an automatic package", "package automatic p; function int f(int a); int t; t = a; f = t; endfunction endpackage\nmodule m #(int N = 0); import p::*; int a, b, c;\n always_comb b = f(a);\n always_comb c = f(a);\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", nil, ""},
	{"a static one of an automatic package", "package automatic p; function static int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0); import p::*; int a, b;\n always_comb b = f(a);\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", []int{3}, ""},
	{"of an automatic module, from a nested one", "module automatic top; int a; function int f(int a); f = a; endfunction\n module i #(int N = 0); int b;\n always_comb b = f(a);\n endmodule\n i x(); i #(1) y();\nendmodule", nil, ""},
	{"of a class", "package p; class C; static function int f(int a); f = a; endfunction endclass endpackage\nmodule m #(int N = 0); int a, b;\n always_comb b = p::C::f(a);\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", nil, ""},
	{"of the module itself", "module m #(int N = 0); int a, b; function int f(int a); f = a; endfunction\n always_comb b = f(a);\nendmodule\nmodule top; m x(); m #(1) y(); m z(); endmodule", nil, ""},
	{"of the generate block", "module top; int a, b [2];\n for (genvar g = 0; g < 2; g++) begin function int f(int a); f = a; endfunction\n always_comb b[g] = f(a); end\nendmodule", nil, ""},
	{"of an interface", "interface I #(int N = 0); int a, b; function int f(int a); f = a; endfunction\n always_comb b = f(a);\nendinterface\nmodule top; I x(); I #(1) y(); I z(); endmodule", nil, ""},

	// What has to be constant is worked out at elaboration time (LRM 13.4.3).
	{"in a dimension", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0)(input logic [7:0] a); logic [7:0] b;\n always_comb begin logic [p::f(N):0] t; t = a[0]; b = t; end\nendmodule\nmodule top; logic [7:0] a; m x(a); m #(1) y(a); endmodule", nil, ""},
	{"in a part-select", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0)(input logic [7:0] a); logic [7:0] b;\n always_comb b = a[p::f(N):0];\nendmodule\nmodule top; logic [7:0] a; m x(a); m #(1) y(a); endmodule", nil, "slang takes the procedure to call it"},
	{"in the width of an indexed part-select", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0)(input logic [7:0] a); logic [7:0] b;\n always_comb b = a[0+:p::f(N)+1];\nendmodule\nmodule top; logic [7:0] a; m x(a); m #(1) y(a); endmodule", nil, "slang takes the procedure to call it"},
	{"in a replication", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0)(input logic [7:0] a); logic [7:0] b;\n always_comb b = {p::f(N)+1{a[0]}};\nendmodule\nmodule top; logic [7:0] a; m x(a); m #(1) y(a); endmodule", nil, "slang takes the procedure to call it"},
	{"in a localparam and a cast", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0)(input logic [7:0] a); logic [7:0] b;\n always_comb begin localparam int L = p::f(N); b = L + p::f(8)'(a); end\nendmodule\nmodule top; logic [7:0] a; m x(a); m #(1) y(a); endmodule", nil, ""},
	{"in $bits", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0)(input logic [7:0] a); logic [7:0] b;\n always_comb b = $bits(p::f(a));\nendmodule\nmodule top; logic [7:0] a; m x(a); m #(1) y(a); endmodule", nil, ""},
	{"in a static initializer", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0)(input logic [7:0] a); logic [7:0] b;\n always_comb begin static int s = p::f(N); b = s; end\nendmodule\nmodule top; logic [7:0] a; m x(a); m #(1) y(a); endmodule", nil, ""},
	{"in an automatic initializer", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0)(input logic [7:0] a); logic [7:0] b;\n always_comb begin automatic int s = p::f(a); b = s; end\nendmodule\nmodule top; logic [7:0] a; m x(a); m #(1) y(a); endmodule", []int{3}, ""},
	{"in an index", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0)(input logic [7:0] a); logic [7:0] b;\n always_comb b = a[p::f(N)];\nendmodule\nmodule top; logic [7:0] a; m x(a); m #(1) y(a); endmodule", []int{3}, ""},
	{"in the bound of a loop", "package p; function int f(int a); f = a; endfunction endpackage\nmodule m #(int N = 0)(input logic [7:0] a); logic [7:0] b;\n always_comb begin b = 0; for (int i = 0; i < p::f(4); i++) b[i] = a[i]; end\nendmodule\nmodule top; logic [7:0] a; m x(a); m #(1) y(a); endmodule", []int{3}, ""},

	{"a static task", "package p; task t(input int a, output int o); int z; z = a; o = z; endtask endpackage\nmodule m #(int N = 0); import p::*; int a, b;\n always_comb t(a, b);\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", nil, ""},
	{"nothing but a return", "package p; function int f(int a); return a; endfunction endpackage\nmodule m #(int N = 0); import p::*; int a, b;\n always_comb b = f(a);\nendmodule\nmodule top; m x(); m #(1) y(); endmodule", nil, ""},
}

// neverRunRows are assignments that a constant keeps from being run, in procedures that
// are to be the only one to assign a variable (see sema/driverguards.go). They count
// where the text alone shows two procedures written separately that assign the same
// part, and not where that takes the values of an instance or iteration, or where the
// two are copies of one procedure. Each comes with one that differs in what is run.
var neverRunRows = []nestedRow{
	{"a shift register, always_ff", "module top(input logic c, d); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c)\n  if (i > 0) s[i] <= s[i-1];\n  else s[0] <= d;\nendmodule", nil, ""},
	{"whose first two both load", "module top(input logic c, d); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c)\n  if (i > 1) s[i] <= s[i-1];\n  else s[0] <= d;\nendmodule", []int{4}, ""},
	{"a shift register, always_comb", "module top(input logic c, d); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) always_comb\n  if (i > 0) s[i] = c;\n  else s[0] = d;\nendmodule", nil, ""},
	{"whose second writes the first bit too", "module top(input logic c, d); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) always_comb\n  if (i > 1) s[i] = c;\n  else s[0] = d;\nendmodule", []int{4}, ""},
	{"a shift register, always_latch", "module top(input logic c, d); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) always_latch\n  if (i > 0) begin if (c) s[i] = d; end\n  else if (c) s[0] = d;\nendmodule", nil, ""},
	{"with two latches of the first bit", "module top(input logic c, d); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) always_latch\n  if (i > 1) begin if (c) s[i] = d; end\n  else if (c) s[0] = d;\nendmodule", []int{4}, ""},
	{"a shift register by a case", "module top(input logic c, d); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c) case (i)\n  0: s[0] <= d;\n  default: s[i] <= s[i-1];\n endcase\nendmodule", nil, ""},
	{"by a case with two items the same", "module top(input logic c, d); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c) case (i)\n  0, 1: s[0] <= d;\n  default: s[i] <= s[i-1];\n endcase\nendmodule", []int{3}, ""},
	{"split into two in the block", "module top(input logic c, d); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) begin\n  always_ff @(posedge c) if (i == 0) s[0] <= d;\n  always_ff @(posedge c) if (i > 0) s[i] <= s[i-1];\n end\nendmodule", nil, ""},
	{"split, and both run", "module top(input logic c, d); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) begin\n  always_ff @(posedge c) if (i == 0) s[0] <= d;\n  always_ff @(posedge c) if (i >= 0) s[i] <= d;\n end\nendmodule", []int{4}, ""},
	{"the first stage outside the loop", "module top(input logic c, d); logic [3:0] s;\n always_ff @(posedge c) s[0] <= d;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c)\n  if (i > 0) s[i] <= s[i-1];\nendmodule", nil, ""},
	{"and in it", "module top(input logic c, d); logic [3:0] s;\n always_ff @(posedge c) s[0] <= d;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c)\n  if (i >= 0) s[i] <= d;\nendmodule", []int{4}, ""},
	{"and in a branch of it not taken", "module top(input logic c, d); logic [3:0] s;\n always_ff @(posedge c) s[0] <= d;\n for (genvar i = 1; i < 4; i++) always_ff @(posedge c)\n  if (i > 0) s[i] <= s[i-1];\n  else s[0] <= d;\nendmodule", nil, "a genvar decides that there are any copies"},
	{"one copy runs", "module top(input logic c, d); logic v;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c) if (i < 1) v <= d;\nendmodule", nil, ""},
	{"two copies run", "module top(input logic c, d); logic v;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c) if (i < 2) v <= d;\nendmodule", []int{2}, ""},
	{"no copy runs", "module top(input logic c, d); logic v;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c) if (i > 8) v <= d;\nendmodule", nil, ""},
	{"any copy may run", "module top(input logic c, d, input int k); logic v;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c) if (k == i) v <= d;\nendmodule", []int{2}, ""},
	{"a loop runs in one copy", "module top(input logic c); logic v;\n for (genvar i = 0; i < 4; i++) always_comb for (int k = i; k < 1; k++) v = c;\nendmodule", nil, ""},
	{"a loop runs in two", "module top(input logic c); logic v;\n for (genvar i = 0; i < 4; i++) always_comb for (int k = i; k < 2; k++) v = c;\nendmodule", []int{2}, ""},
	{"a loop on the element of each copy", "module top(input logic c); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) always_comb for (int k = 0; k < 4; k++) if (k == i) s[k] = c;\nendmodule", nil, ""},
	{"and on the one after it", "module top(input logic c); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) always_comb for (int k = 0; k < 4; k++) if (k == i || k == i + 1) s[k] = c;\nendmodule", []int{2}, ""},

	{"two that never both run", "module m #(int N = 0) (input logic c); logic v;\n always_ff @(posedge c) if (N) v <= 0;\n always_ff @(posedge c) if (!N) v <= 1;\nendmodule\nmodule top(input logic c); m #(1) u(c); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"in a block that N decides on", "module m #(int N = 0) (input logic c); logic v;\n if (N) begin always_ff @(posedge c) if (N) v <= 0;\n always_ff @(posedge c) if (!N) v <= 1; end\nendmodule\nmodule top(input logic c); m #(1) u(c); endmodule", nil, "N decides that there is a block"},
	{"in a block that is not", "module m #(int N = 0) (input logic c); logic v;\n if (N) begin always_ff @(posedge c) if (N) v <= 0;\n always_ff @(posedge c) if (!N) v <= 1; end\nendmodule\nmodule top(input logic c); m #(0) u(c); endmodule", nil, ""},
	{"at an element that a parameter gives", "module m #(int N = 0, P = 1) (input logic c); logic [3:0] s;\n always_ff @(posedge c) if (N) s[P] <= 0;\n always_ff @(posedge c) if (!N) s[P] <= 1;\nendmodule\nmodule top(input logic c); m u(c); endmodule", nil, ""},
	{"and both run", "module m #(int N = 0, P = 1) (input logic c); logic [3:0] s;\n always_ff @(posedge c) if (!N) s[P] <= 0;\n always_ff @(posedge c) if (!N) s[P] <= 1;\nendmodule\nmodule top(input logic c); m u(c); endmodule", []int{3}, ""},
	{"an element that a parameter gives, and all of it", "module m #(int N = 0, P = 1) (input logic c); logic [3:0] s;\n always_ff @(posedge c) if (N) s[P] <= 0;\n always_ff @(posedge c) if (!N) s <= 1;\nendmodule\nmodule top(input logic c); m u(c); endmodule", nil, "CheckStatements reports it, slang does not"},
	{"at the element of each iteration", "module m #(int N = 0) (input logic c); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) begin always_ff @(posedge c) if (N) s[i] <= 0;\n always_ff @(posedge c) if (!N) s[i] <= 1; end\nendmodule\nmodule top(input logic c); m u(c); endmodule", nil, ""},

	{"a package's variable, one instance runs", "package p; logic v; endpackage\nmodule m #(int N = 0) (input logic c); import p::*;\n always_ff @(posedge c) if (N == 0) v <= 1;\nendmodule\nmodule top(input logic c); m #(0) a(c); m #(1) b(c); endmodule", nil, ""},
	{"two instances run", "package p; logic v; endpackage\nmodule m #(int N = 0) (input logic c); import p::*;\n always_ff @(posedge c) if (N < 5) v <= 1;\nendmodule\nmodule top(input logic c); m #(0) a(c); m #(1) b(c); endmodule", []int{3}, ""},
	{"a package's variable, two modules", "package p; logic v; endpackage\nmodule a #(int N = 0) (input logic c); import p::*;\n always_ff @(posedge c) if (N) v <= 1;\nendmodule\nmodule b(input logic c); import p::*;\n always_ff @(posedge c) v <= 0;\nendmodule\nmodule top(input logic c); a a(c); b b(c); endmodule", []int{6}, "the text shows both; slang leaves out what is never run"},
	{"a nested module, one instance runs", "module top(input logic c); logic v;\n module n #(int N = 0) ();\n  always_ff @(posedge c) if (N == 0) v <= 1;\n endmodule\n n #(0) a(); n #(1) b();\nendmodule", nil, ""},
	{"two instances of it run", "module top(input logic c); logic v;\n module n #(int N = 0) ();\n  always_ff @(posedge c) if (N < 5) v <= 1;\n endmodule\n n #(0) a(); n #(1) b();\nendmodule", []int{3}, ""},

	{"a static function, one copy calls it", "module top(input logic c); int x [4];\n function int f(int a); f = a; endfunction\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c)\n  if (i == 0) x[i] <= f(1); else x[i] <= 0;\nendmodule", nil, "slang does not leave out a call that is never run"},
	{"two copies call it", "module top(input logic c); int x [4];\n function int f(int a); f = a; endfunction\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c)\n  if (i < 2) x[i] <= f(1); else x[i] <= 0;\nendmodule", []int{4}, ""},
	{"a function writes v, one copy calls it", "module top(input logic c); logic v;\n function automatic void g(); v = c; endfunction\n for (genvar i = 0; i < 4; i++) always_comb if (i == 0) g();\nendmodule", nil, "slang does not leave out a call that is never run"},
	{"two copies call that", "module top(input logic c); logic v;\n function automatic void g(); v = c; endfunction\n for (genvar i = 0; i < 4; i++) always_comb if (i < 2) g();\nendmodule", []int{3}, ""},
}

func TestDriversInCopies(t *testing.T) { checkNestedRows(t, neverRunRows) }

// TestDriversInCopiesReported looks at what is said of two copies of one procedure,
// which a reader would else take for a mistake: both are at the same line.
func TestDriversInCopiesReported(t *testing.T) {
	for _, c := range []struct{ src, want, other string }{
		{"module top(input logic c, d); logic v;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c) if (i < 2) v <= d;\nendmodule",
			`variable "v" is driven by the same always_ff in two generate iterations or instances`, "the other driver is this one in another instance or generate block"},
		{"module top(input logic c, d); logic [3:0] s;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c) if (i > 0) s[i-1] <= d;\n else s[0] <= d;\nendmodule",
			`variable "s" is driven by the same always_ff in two generate iterations or instances`, "the other driver"},
		{"module top(input logic c, d); logic v;\n for (genvar i = 0; i < 4; i++) assign v = d;\nendmodule",
			`variable "v" is driven by the same continuous assignment in two generate iterations or instances`, "the other driver is this one in another instance or generate block"},
		{"module top(input logic c, d); logic v;\n for (genvar i = 0; i < 1; i++) begin always_ff @(posedge c) v <= d;\n always_ff @(posedge c) v <= !d; end\nendmodule",
			`variable "v" is driven by always_ff and by always_ff`, "the other driver"},
	} {
		_, ds := elaborate(t, c.src, Options{CheckAssignments: true})
		if len(ds) != 1 || ds[0].Message != c.want || len(ds[0].Related) != 1 || ds[0].Related[0].Message != c.other {
			t.Errorf("%s:\ngot %+v", c.src, ds)
		}
	}
}

// TestDriversInCopiesAfterEdits changes the parameter that decides which copies run,
// in a file of its own, and then the condition.
func TestDriversInCopiesAfterEdits(t *testing.T) {
	const m = "module m #(int N = 0) (input logic c); import p::*; logic [3:0] s; logic v;\n for (genvar i = 0; i < 4; i++) always_ff @(posedge c)\n  if (i > N) s[i] <= s[i-1]; else s[0] <= c;\n always_ff @(posedge c) if (N == 7) g <= c;\nendmodule\n"
	top := func(ns ...int) string {
		s := "module top(input logic c);"
		for i, n := range ns {
			s += fmt.Sprintf(" m #(%d) u%d(c);", n, i)
		}
		return s + " endmodule\n"
	}
	ed := newEditor(map[string]string{"p.sv": "package p; logic g; endpackage\n", "m.sv": m, "top.sv": top(0)})
	for n, s := range []struct {
		file, text string
		want       int
	}{
		{"top.sv", top(0, 0), 0},
		{"top.sv", top(1), 1},
		{"top.sv", top(0, 1, 2), 1},
		{"top.sv", top(0), 0},
		{"top.sv", top(7), 1},
		{"top.sv", top(7, 7), 2}, // and g
		{"top.sv", top(7, 0), 1},
		{"m.sv", strings.Replace(m, "i > N", "i > 0", 1), 0},
		{"top.sv", top(7, 7), 1},
		{"m.sv", strings.Replace(strings.Replace(m, "i > N", "i > 0", 1), "N == 7", "N < 7", 1), 0},
		{"top.sv", top(1, 2), 1},
		{"m.sv", strings.Replace(m, "N == 7", "0", 1), 1},
		{"top.sv", top(0, 0), 0},
	} {
		ed.srcs[s.file] = s.text
		inc, ids, scr, sds := ed.elaborate(Options{CheckAssignments: true})
		if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
			t.Errorf("step %d: incremental elaboration differs from scratch:\n%s", n, firstDifference(b, a))
		}
		got := 0
		for _, d := range sds {
			if d.Code == diag.CodeMultipleDrivers {
				got++
			}
		}
		if got != s.want {
			t.Errorf("step %d: %d conflicts, want %d: %v", n, got, s.want, sds)
		}
	}
}

func TestDriversOfFunctions(t *testing.T) { checkNestedRows(t, functionDriverRows) }

// TestDriversOfFunctionsReported looks at what is said of the result and the
// variables of a function: the process that is reported does not name them, and an
// automatic function is the remedy unless the variable is declared static.
func TestDriversOfFunctionsReported(t *testing.T) {
	for _, c := range []struct{ decl, want string }{
		{"function int f(int a); f = a; endfunction", `the result of static function "f", which every call shares, is driven by the same always_comb in two generate iterations or instances; declare the function automatic to give each call its own`},
		{"function int f(int a); int t; t = a; return t; endfunction", `variable "t" of static function "f", which every call shares, is driven by the same always_comb in two generate iterations or instances; declare the function automatic to give each call its own`},
		{"function automatic int f(int a); static int t; t = a; return t; endfunction", `static variable "t" of function "f", which every call shares, is driven by the same always_comb in two generate iterations or instances`},
	} {
		_, ds := elaborate(t, "package p; "+c.decl+" endpackage\nmodule m; int a, b;\n always_comb b = p::f(a);\nendmodule\nmodule top; m x(); m y(); m z(); endmodule", Options{})
		if len(ds) != 1 || ds[0].Message != c.want || ds[0].Clause != "6.5, 9.2.2.2, 13.4.2" {
			t.Errorf("%s: got %+v", c.decl, ds)
		}
	}
}

func TestDriversByValue(t *testing.T) { checkNestedRows(t, valueDriverRows) }

// TestDriversByValueReported looks at the place of the other driver where that is
// the same assignment.
func TestDriversByValueReported(t *testing.T) {
	_, ds := elaborate(t, "module top; logic e;\n for (genvar g = 0; g < 3; g++) assign e = 1;\nendmodule", Options{})
	if len(ds) != 1 || ds[0].Clause != "6.5, 10.3.2" || len(ds[0].Related) != 1 {
		t.Fatalf("got %+v", ds)
	}
	if r := ds[0].Related[0]; r.Range.Line != 1 || !strings.Contains(r.Message, "another instance or generate block") {
		t.Errorf("got %+v", r)
	}
}

// TestDriversByValueAfterEdits changes, one file at a time, what decides on a
// conflict in a module whose own file stays as it is, or is all that changes.
func TestDriversByValueAfterEdits(t *testing.T) {
	const m = "module m #(int N = 0) (I p); logic [7:0] e, f, g;\n assign e[0] = 1; assign e[N] = 1;\n assign f[1] = 1; assign f[p.W] = 1;\n d u(g[N]); assign g[3] = 1;\nendmodule\n"
	ed := newEditor(map[string]string{
		"m.sv": m, "z.sv": "module z; endmodule\n",
		"i.sv":   "interface I #(int W = 0); endinterface\n",
		"d.sv":   "module d(input logic o); endmodule\n",
		"top.sv": "module top; I i(); m #(1) a(i); endmodule\n",
	})
	for n, s := range []struct {
		file, text string
		want       int
	}{
		{"z.sv", "module z; logic q; endmodule\n", 0},
		{"top.sv", "module top; I i(); m #(0) a(i); endmodule\n", 1},
		{"top.sv", "module top; I i(); m #(0) a(i); m #(0) b(i); endmodule\n", 1},
		{"top.sv", "module top; I i(); m #(3) a(i); endmodule\n", 0},
		{"top.sv", "module top; I i(); m #(3) a(i); defparam a.N = 0; endmodule\n", 1},
		{"top.sv", "module top; I i(); m #(3) a(i); endmodule\n", 0},
		{"d.sv", "module d(output logic o); assign o = 1; endmodule\n", 1},
		{"d.sv", "module d(input logic o); endmodule\n", 0},
		{"d.sv", "", 0},
		{"d.sv", "module d(output logic o); assign o = 1; endmodule\n", 1},
		{"d.sv", "module d(input logic o); endmodule\n", 0},
		{"i.sv", "interface I #(int W = 1); endinterface\n", 1},
		{"i.sv", "interface I; int W; endinterface\n", 0},                // not constant, an error of its own
		{"i.sv", "interface I; localparam int W = 1; endinterface\n", 0}, // CheckStatements reports it
		{"i.sv", "interface I #(int V = 1); localparam int W = V; endinterface\n", 1},
		{"i.sv", "interface I #(int W = 2); endinterface\n", 0},
		{"m.sv", strings.Replace(m, "e[N]", "e[N-3]", 1), 1},
		{"m.sv", strings.Replace(m, "assign e[N] = 1;", "if (N == 3) assign e = 1;", 1), 1},
		{"m.sv", strings.Replace(m, "assign e[N] = 1;", "if (N == 2) assign e = 1;", 1), 0},
		{"top.sv", "module top; I i(); m #(2) a(i); endmodule\n", 1},
		{"m.sv", m, 0},
	} {
		ed.srcs[s.file] = s.text
		inc, ids, scr, sds := ed.elaborate(Options{CheckAssignments: true})
		if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
			t.Errorf("step %d: incremental elaboration differs from scratch:\n%s", n, firstDifference(b, a))
		}
		fresh := sema.NewCompilation(sema.Options{})
		for _, f := range ed.files() {
			fresh.AddFile(f)
		}
		if a, b := fmt.Sprint(ed.comp.Model().CheckStatements()), fmt.Sprint(fresh.Model().CheckStatements()); a != b {
			t.Errorf("step %d: the check of the source gives\n%s, from scratch\n%s", n, a, b)
		}
		got := 0
		for _, d := range sds {
			if d.Code == diag.CodeMultipleDrivers {
				got++
			}
		}
		if got != s.want {
			t.Errorf("step %d: %d conflicts, want %d: %v", n, got, s.want, sds)
		}
	}
}

// TestDriversInLoopsAfterEdits changes the subroutines, in files of their own, that a
// loop gives its variable to: whether they write it decides on what the loop writes.
func TestDriversInLoopsAfterEdits(t *testing.T) {
	const f = "function automatic void f(%s int x); endfunction "
	s := func(dir string) string { return "module s; " + fmt.Sprintf(f, dir) + "endmodule\n" }
	i := func(dir string) string { return "interface I; " + fmt.Sprintf(f, dir) + "endinterface\n" }
	ed := newEditor(map[string]string{
		"m.sv": "module m (I p); logic [7:0] e, g, h, j; virtual I v;\n s u ();\n assign e[6] = 1, g[6] = 1, h[6] = 1, j[6] = 1;\n" +
			" initial for (int i = 0; i < 3; i++) begin e[i] = 0; u.f(i); end\n initial for (int i = 0; i < 3; i++) begin g[i] = 0; p.f(i); end\n" +
			" initial for (int i = 0; i < 3; i++) begin h[i] = 0; v.f(i); end\n initial for (int i = 0; i < 3; i++) begin j[i] = 0; top.w.f(i); end\nendmodule\n",
		"s.sv": s("input"), "i.sv": i("input"), "top.sv": "module top; I i(); s w(); m a(i); endmodule\n",
	})
	for n, step := range []struct {
		file, text string
		want       int
	}{
		{"s.sv", s("input"), 0}, {"s.sv", s("output"), 2}, {"i.sv", i("ref"), 4}, {"s.sv", s("const ref"), 2}, {"i.sv", i("input"), 0},
		{"top.sv", "module top; I i(); m a(i); endmodule\n", 0}, {"s.sv", s("inout"), 1}, {"top.sv", "module top; I i(); s w(); m a(i); endmodule\n", 2},
	} {
		ed.srcs[step.file] = step.text
		inc, ids, scr, sds := ed.elaborate(Options{CheckAssignments: true})
		if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
			t.Errorf("step %d: incremental elaboration differs from scratch:\n%s", n, firstDifference(b, a))
		}
		got := 0
		for _, d := range append(sds, ed.comp.Model().CheckStatements()...) {
			if d.Code == diag.CodeMultipleDrivers {
				got++
			}
		}
		if got != step.want {
			t.Errorf("step %d: %d conflicts, want %d", n, got, step.want)
		}
	}
}

// TestDriversLeftToElaboration says for which modules elaboration has nothing to
// judge: most. The writes of a variable are left to it only where the parameters
// or the generate constructs may make two of them conflict.
func TestDriversLeftToElaboration(t *testing.T) {
	for _, c := range []struct {
		name, src string
		left      bool
	}{
		{"no generate construct or parameter", "module top; int v; logic [3:0] e; assign v = 1; assign v = 2; assign e[0] = 1; assign e[1] = 1; endmodule", false},
		{"an element in each iteration", "module top; logic [7:0] e; for (genvar g = 0; g < 8; g++) assign e[g] = 1; endmodule", false},
		{"an element in each of two loops", "module top; logic [7:0] e [4]; for (genvar g = 0; g < 4; g++) for (genvar h = 0; h < 8; h++) always_comb e[g][h] = 1; endmodule", false},
		{"a loop within, not told apart", "module top; logic [7:0] e [4]; for (genvar g = 0; g < 4; g++) for (genvar h = 0; h < 8; h++) always_comb e[g] = h; endmodule", true},
		{"branches of one if", "module top #(int N = 0); logic e; if (N == 0) assign e = 1; else if (N == 1) assign e = 0; else always_comb e = 1; endmodule", false},
		{"branches of one if in a loop", "module top #(int N = 0); logic [3:0] e; for (genvar g = 0; g < 4; g++) if (N == g) assign e[g] = 1; else always_comb e[g] = 1; endmodule", false},
		{"branches of two ifs", "module top #(int N = 0); logic e; if (N == 0) assign e = 1; if (N == 1) assign e = 0; endmodule", true},
		{"branches of one case", "module top #(int N = 0); logic e; case (N) 0: assign e = 1; default: assign e = 0; endcase endmodule", false},
		{"one write", "module top #(int N = 0); logic [3:0] e; assign e[N] = 1; endmodule", false},
		{"one process", "module top #(int N = 0); logic [3:0] e; always_comb begin e[0] = 1; e[N] = 1; end endmodule", false},
		{"no exclusive write", "module top #(int N = 0); logic [3:0] e; initial e[0] = 1; initial e[N] = 1; endmodule", false},
		{"a parameter as index", "module top #(int N = 0); logic [3:0] e; assign e[0] = 1; assign e[N] = 1; endmodule", true},
		{"a parameter that nothing overrides", "module top #(int N = 0); localparam L = 1; logic [3:0] e; assign e[0] = 1; assign e[L] = 1; endmodule", false},
		{"members", "module top #(int N = 0); struct { logic [3:0] a, b; } e; assign e.a[0] = 1; assign e.b[N] = 1; endmodule", false},
		{"a variable of a block", "module top; for (genvar g = 0; g < 4; g++) begin logic e; assign e = 1; end endmodule", false},
		{"a nested module's own", "module top; module i; int v; assign v = 1; endmodule if (1) i u(); endmodule", false},
	} {
		m := compile(t, map[string]string{"t.sv": c.src}).Model()
		if left := m.Drivers(func() bool { return false }) != nil; left != c.left {
			t.Errorf("%s: left to elaboration: %v, want %v", c.name, left, c.left)
		}
	}
}

// TestDriversWhateverElseCosts has a conflict in one module beside others with many
// loop iterations to go through, before it and in many instances. What those cost
// must not hide it.
func TestDriversWhateverElseCosts(t *testing.T) {
	for _, index := range []string{"2*i + N", "i ^ N"} {
		src := "module a #(int N = 0) (output logic [16383:0] e); always_comb for (int i = 0; i < 4000; i++) e[" + index + "] = 1; assign e[16000] = 0; endmodule\n" +
			"module z #(int N = 2) (output logic [9:0] e); always_comb for (int i = 0; i < 4; i++) e[i ^ N] = 1;\n assign e[3] = 0; endmodule\n" +
			"module top; logic [9:0] q; logic [16383:0] w [300]; for (genvar g = 0; g < 300; g++) a #(g) u(w[g]); z #(1) y(q); endmodule"
		_, ds := elaborate(t, src, Options{})
		if len(ds) != 1 || ds[0].Code != diag.CodeMultipleDrivers || ds[0].Range.Line != 2 {
			t.Errorf("%s: got %v", index, ds)
		}
	}
}

// BenchmarkNestedDrivers elaborates many instances of a module in which a nested
// one, of a generate block, writes a variable of the module (LRM 6.5, 23.4).
func BenchmarkNestedDrivers(b *testing.B) {
	const src = "module m #(int N = 1) (input clk); logic [31:0] s, r;\n module n; assign s = N; endmodule\n if (1) begin : x n u(); end\n always_comb r = s;\nendmodule\nmodule top(input clk);\n for (genvar i = 0; i < 10000; i++) begin : k m #(i % 4) u(clk); end\nendmodule"
	b.ReportAllocs()
	for range b.N {
		if d, _ := elaborateLenient("n.sv", src, Options{}); d.Count < 40000 {
			b.Fatalf("%d nodes", d.Count)
		}
	}
}

// conflicts are the lines of the conflicts of drivers in src that either the check of
// the source or elaboration reports.
func conflicts(t *testing.T, src string) (lines []int) {
	t.Helper()
	comp := compile(t, map[string]string{"t.sv": src})
	_, ds := Elaborate(context.Background(), comp, Options{CheckAssignments: true})
	for _, d := range append(ds, comp.Model().CheckStatements()...) {
		switch d.Code {
		case diag.CodeMultipleDrivers:
			lines = append(lines, d.Range.Line+1)
		default:
			t.Errorf("%s\nunexpected: %+v", src, d)
		}
	}
	return lines
}

// constantGuards are statements around an assignment, by whether constants let it
// be run (LRM 12.4, 12.5, 12.7), with the parameters they need. c varies. slang
// agrees on each, but for one.
var constantGuards = []struct {
	params, before, after string
	runs                  bool
}{
	// Any operator may be the condition of a loop (LRM 12.7.1).
	{"", "for (int i = 0; i == 0; i++)", "", true},
	{"", "for (int i = 0; i == 1; i++)", "", false},
	{"", "for (int i = 0; i < 0; i++)", "", false},
	{"", "for (int i = 0; i <= 0; i++)", "", true},
	{"", "for (int i = 0; i > 0; i--)", "", false},
	{"", "for (int i = 0; i >= 0; i--)", "", true},
	{"", "for (int i = 0; i != 4; i++)", "", true},
	{"", "for (int i = 4; i != 4; i++)", "", false},
	{"", "for (int i = 0; i !== 4; i++)", "", true},
	{"", "for (int i = 4; i !== 4; i++)", "", false},
	{"", "for (int i = 0; i !=? 4; i++)", "", true},
	{"", "for (int i = 0; i ==? 4; i++)", "", false},
	{"", "for (int i = 0; i - 4; i++)", "", true},
	{"", "for (int i = 4; i - 4; i++)", "", false},
	{"", "for (int i = 0; i ^ 4; i++)", "", true},
	{"", "for (int i = 4; i ^ 4; i++)", "", false},
	{"", "for (int i = 0; i; i++)", "", false},
	{"", "for (int i = 3; i; i--)", "", true},
	{"", "for (int i = 0; i && 1; i++)", "", false},
	{"", "for (int i = 1; i && 1; i--)", "", true},
	{"", "for (int i = 0; !(i == 4); i++)", "", true},
	{"", "for (int i = 0; 0 <= i && i < 4; i++)", "", true},
	{"", "for (int i = 0; i > 0 || i < 0; i++)", "", false},
	{"", "for (int i = 0; (i & 3) < 1; i++)", "", true},
	{"", "for (int i = 0; i inside {0, 1}; i++)", "", true},
	{"", "for (int i = 0; i inside {1, 2}; i++)", "", false},
	{"", "for (int i = 0; 4 > i; i++)", "", true},
	{"", "for (int i = 0; i < 4 && c; i++)", "", true},
	{"", "for (int i = 0; i > 4 && c; i++)", "", false},
	{"", "for (int i = 0; ; i++)", "", true},

	// The first value is converted to the type of the variable, and that has a say
	// in the comparison (LRM 10.7, 11.8.1).
	{"", "for (int unsigned i = 0; i < -1; i++)", "", true},
	{"", "for (int i = 0; i < -1; i++)", "", false},
	{"", "for (bit [1:0] i = 5; i < 3; i++)", "", true},
	{"", "for (bit [2:0] i = 5; i < 3; i++)", "", false},
	{"", "for (byte i = 200; i < 3; i++)", "", true},
	{"", "for (byte unsigned i = 200; i < 3; i++)", "", false},
	{"", "for (byte i = 100; i < 3; i++)", "", false},
	{"", "for (int i = 'x; i < 3; i++)", "", true},
	{"", "for (integer i = 'x; i < 3; i++)", "", false},
	{"", "for (int i = 2.6; i < 3; i++)", "", false},
	{"", "for (longint i = 64'h1_0000_0000; i < 3; i++)", "", false},
	{"int N = 0", "for (int i = 0; i < N; i++)", "", false},
	{"int N = 1", "for (int i = 0; i < N; i++)", "", true},

	// A condition is true with a nonzero known value, of any width or real, and
	// else false (LRM 12.4).
	{"logic [63:0] N = '1", "if (N)", "", true},
	{"logic [63:0] N = '1", "if (N) ; else", "", false},
	{"logic [127:0] N = 128'h1 << 100", "if (N)", "", true},
	{"logic [127:0] N = 0", "if (N)", "", false},
	{"real N = 1.5", "if (N)", "", true},
	{"real N = 0.5", "if (N)", "", true},
	{"real N = 0.0", "if (N)", "", false},
	{"real N = 0.0", "if (N) ; else", "", true},
	{"logic [1:0] N = 2'b1x", "if (N)", "", true},
	{"logic [1:0] N = 2'b1x", "if (N) ; else", "", false},
	{"logic [1:0] N = 2'b0x", "if (N)", "", false},
	{"logic [1:0] N = 2'b0x", "if (N) ; else", "", true},
	{"logic N = 'z", "if (!N)", "", false},
	{"logic N = 'z", "if (!N) ; else", "", true},
	{"logic [63:0] N = '1", "while (N)", "", true},
	{"real N = 0.5", "while (N)", "", true},
	{"logic N = 'x", "while (N)", "", false},
	{"int N = 0", "if (c && N)", "", false},
	{"int N = 0", "if (c && N) ; else", "", true},
	{"int N = 1", "if (c || N) ; else", "", false},
	{"int N = 1", "if (c && N)", "", true},
	{"logic N = 'x", "if (c && N)", "", false},
	{"logic N = 'x", "if (c || N)", "", true},
	{"logic N = 'x", "if (N ? 3 : 1)", "", true}, // the bit they share is 1 (LRM 11.4.11); slang does not say

	{"logic N = 'x", "case (N) 0: ; 1: ; default:", "endcase", true},
	{"logic N = 'z", "case (N) 1'bz:", "endcase", true},
	{"logic [1:0] N = 2", "casez (N) 2'b1?:", "endcase", true},
	{"logic [1:0] N = 1", "casez (N) 2'b1?:", "endcase", false},
	{"logic [127:0] N = '1", "case (N) '1:", "endcase", true},
	{"byte N = -1", "case (N) -1:", "endcase", true},
	{"int N = 5", "case (N) inside [4:6]:", "endcase", true},
	{"int N = 7", "case (N) inside [4:6]:", "endcase", false},
}

// TestDriversNeverRun puts an assignment under each of constantGuards. One that is
// never run is no driver in an initial, final or plain always, and is one in the
// procedures that are to be the only one to assign a variable, as the text shows the
// two (see neverRunRows).
func TestDriversNeverRun(t *testing.T) {
	for _, g := range constantGuards {
		for _, p := range []struct {
			head, op string
			strict   bool
		}{
			{"initial", "=", false}, {"final", "=", false}, {"always @(posedge k)", "=", false},
			{"always_comb", "=", true}, {"always_latch", "=", true}, {"always_ff @(posedge k)", "<=", true},
		} {
			src := fmt.Sprintf("module m #(parameter %s) (input logic k, c); logic v;\n assign v = 1;\n %s %s v %s 0; %s\nendmodule\nmodule top; logic k, c; m u (k, c); endmodule", g.params, p.head, g.before, p.op, g.after)
			src = strings.Replace(src, "#(parameter ) ", "", 1)
			if got, want := len(conflicts(t, src)), g.runs || p.strict; got > 1 || (got == 1) != want {
				t.Errorf("%s: %d conflicts, want one: %v", src, got, want)
			}
		}
	}
}

// TestDriversNeverRunInCopies puts an assignment under each of constantGuards in a
// generate loop of two: the copies conflict only if it is run, in any procedure that is
// to be the only one to assign a variable.
func TestDriversNeverRunInCopies(t *testing.T) {
	for _, g := range constantGuards {
		for head, op := range map[string]string{"always_comb": "=", "always_latch": "=", "always_ff @(posedge k)": "<="} {
			src := fmt.Sprintf("module m #(parameter %s) (input logic k, c); logic v;\n for (genvar g = 0; g < 2; g++) %s %s v %s 0; %s\nendmodule\nmodule top; logic k, c; m u (k, c); endmodule", g.params, head, g.before, op, g.after)
			src = strings.Replace(src, "#(parameter ) ", "", 1)
			if got := len(conflicts(t, src)); got > 1 || (got == 1) != g.runs {
				t.Errorf("%s: %d conflicts, want one: %v", src, got, g.runs)
			}
		}
	}
}

// TestDriversInLoops writes elements of e by the values that the variable of a loop
// has, which are those of its type (LRM 10.7, 11.4.2, 12.7.1), beside a continuous
// assignment to each element.
func TestDriversInLoops(t *testing.T) {
	for _, c := range []struct {
		loop, index string
		want        string // the elements written
	}{
		{"int i = 0; i < 3; i++", "i", "012"},
		{"int i = 0; 3 > i; i++", "i", "012"},
		{"int i = 0; i !== 3; i++", "i", "012"},
		{"int i = 0; i < 6 && i != 2; i++", "i", "01"},
		{"int i = 1; i < 8; i *= 2", "i", "124"},
		{"int i = 4; i; i >>= 1", "i", "124"},
		{"int i = 6; i >= 0; i -= 3", "i", "036"},
		{"int i = -2; i < 2; i++", "i + 2", "0123"},
		{"bit [1:0] i = 5; i < 3; i++", "i", "12"},
		{"bit [2:0] i = 6; i > 5; i++", "i", "67"},
		{"byte i = 200; i < -54; i++", "i + 56", "01"},
		{"byte i = 126; i > 0; i++", "i - 120", "67"},
		{"byte unsigned i = 254; i > 1; i++", "i - 250", "45"},
		{"int unsigned i = 2; i < 3; i--", "i", "012"},
		{"int unsigned i = 0; i < -1 && i < 2; i++", "i", "01"},
		{"int i = 0; i < 4'd3; i++", "i", "012"},
		{"bit [1:0] i = 0; i < 2; i++", "i + 1", "12"},
		{"bit [1:0] i = 2; i > 1; i++", "i + 1'd1", "03"},
		// It goes round for ever, and has given all its values.
		{"bit [1:0] i = 0; i <= 3; i++", "i", "0123"},
		{"bit [2:0] i = 0; i < 9; i += 2", "i", "0246"},
		{"real r = 0.0; r < 2; r += 1", "int'(r)", "01"},
		{"real r = 0.5; r < 4; r *= 2", "int'(r)", "12"},
		// Two variables go together.
		{"int i = 0, j = 7; i < 3; i++, j--", "i + j - 7", "0"},
		{"int i = 0, j = 3; i < 3; i++, j--", "2 * i + j", "345"},
	} {
		for _, p := range []string{"initial", "always @(posedge k)", "always_comb"} {
			got := ""
			for n := range 8 {
				src := fmt.Sprintf("module top; logic k; logic [7:0] e;\n assign e[%d] = 1;\n %s for (%s) e[%s] = 0;\nendmodule", n, p, c.loop, c.index)
				if len(conflicts(t, src)) > 0 {
					got += fmt.Sprint(n)
				}
			}
			if got != c.want {
				t.Errorf("%s for (%s) e[%s]: writes %q, want %q", p, c.loop, c.index, got, c.want)
			}
		}
	}
}

// TestDriversThroughFunctions has each process write v by calling a function: that is
// a write by the process, as if it were made there (LRM 6.5, 9.2.2.2, 9.5). The one in
// a function is a procedural assignment, also for a continuous assignment that calls it.
func TestDriversThroughFunctions(t *testing.T) {
	const decls = "module s(input int a); endmodule\nmodule d(output int o); assign o = 1; endmodule\nmodule top(input logic k); int v, w, x, y; logic [3:0] e; wire [31:0] n; "
	by := []struct {
		name, src     string // g is the function
		strict, never bool
	}{
		{"initial", "initial x = g(1);", false, false},
		{"always", "always @(posedge k) x = g(1);", false, false},
		{"final", "final x = g(1);", false, false},
		{"a continuous assignment", "assign x = g(1);", false, false},
		{"an input port", "s u (g(1));", false, false},
		{"always_comb", "always_comb x = g(1);", true, false},
		{"always_ff", "always_ff @(posedge k) x <= g(1);", true, false},
		{"another function", "function automatic int h(int a); return g(a); endfunction initial x = h(1);", false, false},
		{"a call that is never run", "initial if (0) x = g(1);", false, true},
		{"the initial value of a variable", "int z = g(1);", false, true},
	}
	for _, c := range []struct {
		name, src     string
		strict, plain bool // whether it is to be the only one, or a procedure like others
	}{
		{"always_comb", "always_comb v = w;", true, false},
		{"always_latch", "always_latch if (k) v = w;", true, false},
		{"always_ff", "always_ff @(posedge k) v <= w;", true, false},
		{"a continuous assignment", "assign v = w;", true, false},
		{"an output port", "d q (v);", true, false},
		{"initial", "initial v = w;", false, true},
		{"always @*", "always @* v = w;", false, true},
	} {
		for _, lifetime := range []string{"automatic", "static"} {
			for _, b := range by {
				src := decls + "function " + lifetime + " int g(int a); v = a; return a; endfunction\n" + c.src + "\n" + b.src + "\nendmodule"
				if got, want := conflicts(t, src), !b.never && (c.strict || b.strict); len(got) > 1 || (len(got) == 1) != want {
					t.Errorf("%s beside %s, %s function: got %v, want one: %v", c.name, b.name, lifetime, got, want)
				}
			}
		}
	}
	for _, c := range []struct {
		name, src string
		want      int
	}{
		{"another element", "function automatic void g(); e[1] = 1; endfunction assign e[0] = 1; initial g();", 0},
		{"the same element", "function automatic void g(); e[1] = 1; endfunction assign e[1] = 1; initial g();", 1},
		{"any element", "function automatic void g(int i); e[i] = 1; endfunction assign e[1] = 1; initial g(2);", 1},
		{"elements in a loop", "function automatic void g(); for (int i = 0; i < 3; i++) if (i != 1) e[i] = 1; endfunction assign e[1] = 1, e[3] = 1; initial g();", 0},
		{"the one that its caller assigns", "function automatic int g(); y = 1; return 2; endfunction assign y = g();", 1},
		{"two continuous assignments", "function automatic int g(); v = 1; return 2; endfunction assign x = g(); assign y = g();", 0},
		{"a statement never run", "function automatic void g(); if (0) v = 1; endfunction assign v = 1; initial g();", 0},
		{"functions that call each other", "function automatic int g(int a); if (a > 0) return h(a - 1); v = 1; return 0; endfunction function automatic int h(int a); return g(a); endfunction assign v = 1; initial x = g(2);", 1},
		{"a task", "task automatic g(); v = 1; endtask always_comb v = w; initial g();", 0}, // LRM 9.2.2.2
		{"a reference", "function automatic void g(ref int a); a = 1; endfunction int z1, z2; initial g(z1); initial g(z2);", 0},
	} {
		if got := conflicts(t, decls+c.src+"\nendmodule"); len(got) != c.want {
			t.Errorf("%s: got %v, want %d", c.name, got, c.want)
		}
	}
}

// TestDriversOfArguments writes the arguments of a function, which are shared by all
// its calls if it is static (LRM 13.4.2). That a call sets them is not said to be a
// write by the function.
func TestDriversOfArguments(t *testing.T) {
	for _, c := range []struct {
		name, decl, call string
		want             int
	}{
		{"an input assigned", "function int f(int a); a = a + 1; return a; endfunction", "%s = f(1);", 1},
		{"an input incremented", "function int f(int a); a++; return a; endfunction", "%s = f(1);", 1},
		{"a bit of one", "function int f(int a); a[0] = 1; return a; endfunction", "%s = f(1);", 1},
		{"an input only read", "function int f(int a); return a; endfunction", "%s = f(1);", 0},
		{"an output", "function void f(int a, output int o); o = a; endfunction", "f(1, %s);", 1},
		{"an output not assigned", "function void f(int a, output int o); endfunction", "f(1, %s);", 0},
		{"an inout", "function void f(inout int o); o = o + 1; endfunction", "f(%s);", 1},
		{"in an automatic function", "function automatic void f(int a, output int o); a++; o = a; endfunction", "f(1, %s);", 0},
	} {
		src := "module top; int x, y;\n" + c.decl + "\nalways_comb " + fmt.Sprintf(c.call, "x") + "\nalways_comb " + fmt.Sprintf(c.call, "y") + "\nendmodule"
		if got := conflicts(t, src); len(got) != c.want {
			t.Errorf("%s: got %v, want %d", c.name, got, c.want)
		}
	}
	comp := compile(t, map[string]string{"t.sv": "module top; int x, y; function void f(output int o); o = 1; endfunction always_comb f(x); initial f(y); endmodule"})
	ds := comp.Model().CheckStatements()
	const want = `argument "o" of static function "f", which every call shares, is driven by always_comb and by initial; declare the function automatic to give each call its own`
	if len(ds) != 1 || ds[0].Message != want || ds[0].Clause != "6.5, 9.2.2.2, 13.4.2" {
		t.Errorf("got %+v", ds)
	}
}

// TestDriversWhereBranchesLeave writes v after statements that may go on elsewhere: it is a
// driver if some way comes to it, where a condition that varies as the design runs goes
// either way, and none if no way does (LRM 9.6.2, 12.8).
func TestDriversWhereBranchesLeave(t *testing.T) {
	const comes, not = true, false
	for _, c := range []struct {
		body string // of a block z in the function f; P is 0, and 1 in Q
		want bool
	}{
		// All branches leave, or one does not.
		{"if (x) return; else return; v = 1;", not},
		{"if (x) return; v = 1;", comes},
		{"if (x) return; else ; v = 1;", comes},
		{"if (x) return; else if (y) return; else return; v = 1;", not},
		{"if (x) return; else if (y) return; v = 1;", comes},
		{"if (x) begin if (y) return; else disable z; end else disable f; v = 1;", not},
		{"if (x) begin : b if (y) disable b; return; end else return; v = 1;", comes},
		{"if (x) begin : b if (P) disable b; return; end else return; v = 1;", not},
		{"assert (x) return; else return; v = 1;", not},
		{"assert (x) else return; v = 1;", comes},
		// Those of a case.
		{"case (a) 0: return; 1, 2: disable z; default: return; endcase v = 1;", not},
		{"case (a) 0: return; 1: ; default: return; endcase v = 1;", comes},
		{"case (a) 0: return; 1: return; 2: return; endcase v = 1;", comes},
		{"case (b) 0: return; 1: return; endcase v = 1;", not},
		{"case (b) 0: return; 0: return; endcase v = 1;", comes},
		{"case (b) Q: return; P: return; endcase v = 1;", not},
		{"case (x) 0: return; 1: return; endcase v = 1;", comes}, // it may be x
		{"randcase 1: return; 2: return; endcase v = 1;", not},
		{"randcase 1: return; P: ; endcase v = 1;", not},
		{"randcase 1: return; Q: ; endcase v = 1;", comes},
		{"randcase a: return; endcase v = 1;", comes},                  // no branch is taken for 0
		{"randcase 1'b1: return; 1'b1: return; endcase v = 1;", comes}, // the sum is 0 in one bit
		// In a loop.
		{"for (int i = 0; i < 2; i++) begin if (x) break; else continue; v = 1; end", not},
		{"for (int i = 0; i < 2; i++) if (x) break; else return; v = 1;", comes},
		{"for (int i = 0; i < 2; i++) if (x) disable z; else return; v = 1;", not},
		{"for (int i = 0; i < 2; i++) if (x) continue; else return; v = 1;", comes},
		{"for (int i = 0; i < 2; i++) if (i == 1) if (x) continue; else return; v = 1;", comes},
		{"for (int i = 0; i < 2; i++) if (i == 1) if (x) return; else return; v = 1;", not},
		{"while (x) if (y) return; else return; v = 1;", comes},
		{"do if (y) return; else return; while (x); v = 1;", not},
		// An exit that constants decide on after one that another may go past.
		{"begin : b if (x) disable b; return; end if (P == 0) return; v = 1;", not},
		{"begin : b if (x) disable b; return; end if (P == 1) return; v = 1;", comes},
		{"begin : b for (int i = 0; i < 1; i++) disable b; disable z; end begin : c disable c; v = 1; end", not},
		{"begin : b for (int i = 0; i < 1; i++) disable b; disable z; end begin : c if (x) disable c; v = 1; end", comes},
		{"begin : b begin : c if (x) disable b; disable c; end return; end v = 1;", comes},
		// What does not end.
		{"forever if (x) return; v = 1;", not},
		{"forever if (x) break; v = 1;", comes},
		{"forever if (P) break; v = 1;", not},
		{"while (1) if (x) return; v = 1;", not},
		{"while (Q) if (x) break; v = 1;", comes},
		{"while (P) if (x) return; v = 1;", comes},
		{"do if (x) return; while (Q); v = 1;", not},
		{"for (;;) if (x) return; v = 1;", not},
		{"for (int i = 0; i < 2; i++) begin forever if (x) break; v = 1; end", comes},
		{"for (int i = 0; i < 2; i++) begin forever if (x) return; v = 1; end", not},
		// A return in the code of a randsequence ends its production, and a break the
		// sequence (LRM 18.17.6).
		{"randsequence (m) m : { return; }; endsequence v = 1;", comes},
		{"for (int i = 0; i < 2; i++) begin randsequence (m) m : { break; }; endsequence v = 1; end", comes},
	} {
		src := "module m #(parameter int P = 3, Q = 3) (input logic x, y, input logic [1:0] a, input bit b); int v; assign v = 2;\n function automatic void f(); begin : z " + c.body + " end endfunction\n initial f();\nendmodule\nmodule top(input logic x, y, input logic [1:0] a, input bit b); m #(0, 1) u (.*); endmodule"
		if got := len(conflicts(t, src)) > 0; got != c.want {
			t.Errorf("%s: conflict: %v, want %v", c.body, got, c.want)
		}
	}
	for _, c := range []struct {
		body string // of the block z of an initial
		want bool
	}{
		{"wait (0); v = 1;", not},
		{"wait (1); v = 1;", comes},
		{"wait (x) disable z; v = 1;", not},
		{"wait_order (e, g) disable z; else disable z; v = 1;", not},
		{"wait_order (e, g) disable z; v = 1;", comes},
		{"expect (@(posedge x) y) disable z; v = 1;", comes},
		{"fork disable z; #1; join v = 1;", not},
		{"fork disable z; #1; join_any v = 1;", comes},
		{"fork disable z; disable z; join_any v = 1;", not},
		{"fork disable z; disable z; join_none v = 1;", comes},
		{"fork disable z; v = 1; join", comes},
		{"fork begin disable z; v = 1; end join", not},
	} {
		src := "module top(input logic x, y); event e, g; int v; assign v = 2;\n initial begin : z " + c.body + " end\nendmodule"
		if got := len(conflicts(t, src)) > 0; got != c.want {
			t.Errorf("%s: conflict: %v, want %v", c.body, got, c.want)
		}
	}
}

// TestDriversAfterADisabledBlock writes v after a block that does not end by itself, or where
// only a disable goes on: it is a driver if another process may disable the block while it
// waits, as "Execution shall resume at the statement following the block" (LRM 9.6.2).
func TestDriversAfterADisabledBlock(t *testing.T) {
	const comes, not = true, false
	const wait = "forever @(posedge c) n++;"
	block := func(in string) string { return "initial begin begin : b " + in + " end v = 1; end\n" }
	const disable = "always @(posedge stop) disable b;"
	type row struct {
		name, body string
		want       bool
	}
	rows := []row{
		{"no disable", block(wait), not},
		{"by its name", block(wait) + disable, comes},
		{"from the top", block(wait) + "always @(posedge stop) disable top.b;", comes},
		{"from the root", block(wait) + "always @(posedge stop) disable $root.top.b;", comes},
		{"in a task", block(wait) + "task q; disable b; endtask", comes},
		{"after an exit", "initial begin : z begin : b #10; disable z; end v = 1; end " + disable, comes},
		{"of another block", block(wait) + "always @(posedge stop) begin : k disable k; end", not},
		{"of one of that name in a block", block(wait) + "initial begin : w begin : b #5; end end always @(posedge stop) disable w.b;", not},
		{"of one of that name from the top", block(wait) + "initial begin : w begin : b #5; end end always @(posedge stop) disable top.w.b;", not},
		{"of one of that name next to it", block(wait) + "if (1) begin : g initial begin : b #5; end always @(posedge stop) disable b; end", not},
		{"of an instance", block(wait) + "other u (); always @(posedge stop) disable u.b;", not},
		// In generate blocks.
		{"both in one", "if (1) begin : g " + block(wait) + disable + " end", comes},
		{"into one", "if (1) begin : g " + block(wait) + " end always @(posedge stop) disable g.b;", comes},
		{"into another", "if (1) begin : g " + block(wait) + " end if (1) begin : h initial begin : b #1; end end always @(posedge stop) disable h.b;", not},
		{"into one of a loop", "for (genvar i = 0; i < 2; i++) begin : g initial begin begin : b " + wait + " end if (i == 1) v = 1; end end always @(posedge stop) disable g[1].b;", comes},
		// Blocks in blocks.
		{"of one around it", "initial begin begin : a begin : b " + wait + " end end v = 1; end always @(posedge stop) disable a;", comes},
		{"of one in it", "initial begin begin : a begin : b " + wait + " end forever #1; end v = 1; end always @(posedge stop) disable a.b;", not},
		{"of one in it that is last", "initial begin begin : a begin : b " + wait + " end end v = 1; end always @(posedge stop) disable a.b;", comes},
		// The body of a loop, whose next iteration is run.
		{"a body", "initial for (int i = 0; i < 3; i++) fork begin : b if (i == 1) v = 1; forever #1; end begin #5; disable b; end join", comes},
		{"a body that nothing disables", "initial for (int i = 0; i < 3; i++) begin : b if (i == 1) v = 1; forever #1; end", not},
		// Branches of a fork.
		{"by another branch", "initial begin fork begin : b " + wait + " end begin @(posedge stop); disable b; end join v = 1; end", comes},
		{"by no other branch", "initial begin fork begin : b " + wait + " end begin @(posedge stop); end join v = 1; end", not},
		{"by a branch from before", "initial begin fork begin @(posedge stop); disable b; end join_none begin : b " + wait + " end v = 1; end", comes},
		{"a fork by a branch", "initial begin fork : w " + wait + " begin @(posedge stop); disable w; end join v = 1; end", comes},
		{"a fork from outside", "initial begin fork : b " + wait + " join v = 1; end " + disable, comes},
		{"a block whose branch waits", "initial begin begin : b fork #5; join_none forever n++; end v = 1; end " + disable, not},
		{"a branch that is killed", "process p; initial begin fork begin p = process::self(); " + wait + " end join v = 1; end always @(posedge stop) p.kill();", comes},
		{"by the same process after it", "initial begin begin : b " + wait + " end v = 1; disable b; end", not},
		{"by its process after a join", "initial begin fork begin : b " + wait + " end #1; join v = 1; disable b; end", not},
		// A task that is disabled goes on after its call.
		{"a task", "task run; " + wait + " endtask initial begin run; v = 1; end always @(posedge stop) disable run;", comes},
		{"its own name from the top", "initial begin : z begin : b if (c) disable top.z.b; disable z; end v = 1; end", comes},
	}
	// Only a block that lets others run may be disabled.
	for _, in := range []string{"#1 n++;", "@(posedge c);", "wait (c);", "wait fork;", "wait_order (e, g);", "k();", "k;", "top.k();", "mb.get(n);", "mb.put(n);", "sm.get();", "p.await();", "n = #1 2;", "n = repeat (2) @(posedge c) 2;", "expect (@(posedge c) stop);", "fork n++; join", "fork n++; join_any"} {
		rows = append(rows, row{in, block("forever begin "+in+" end") + disable, comes})
	}
	for _, in := range []string{"n++;", "n <= #1 2;", "wait (1);", "n = f(n);", "f(n);", "$display(n);", "q.push_back(1);", "void'(mb.try_get(n));", "sm.put();", "-> e;", "fork #5; join_none"} {
		rows = append(rows, row{in, block("forever begin "+in+" end") + disable, not})
	}
	for _, c := range rows {
		body := c.body
		if !strings.Contains(body, "process p;") {
			body = "process p; " + body
		}
		src := "module other; initial begin : b #1; end endmodule\nmodule top(input logic c, stop); int v, n; assign v = 2; event e, g; mailbox #(int) mb = new; semaphore sm = new; int q [$]; task k; #1; endtask function automatic int f(int x); return x; endfunction\n" + body + "\nendmodule"
		if got := len(conflicts(t, src)) > 0; got != c.want {
			t.Errorf("%s: conflict: %v, want %v", c.name, got, c.want)
		}
	}
}

// TestDriversOfLongProcesses has conflicts of variables that thousands of statements
// write. The work for each write is not to grow with their number: where it does, each
// of these takes more than the minute it has, and otherwise less than a second.
func TestDriversOfLongProcesses(t *testing.T) {
	lines := func(n int, format string) string {
		var b strings.Builder
		for i := range n {
			b.WriteString(strings.ReplaceAll(format, "#", fmt.Sprint(i)))
			b.WriteByte('\n')
		}
		return b.String()
	}
	chain := func(n int) string {
		var b strings.Builder
		b.WriteString("function automatic void f0(); m[0] = 1; endfunction\n")
		for i := 1; i < n; i++ {
			fmt.Fprintf(&b, "function automatic void f%d(); if (a == %d) m[%d] = 1; f%d(); endfunction\n", i, i, i, i-1)
		}
		return b.String() + fmt.Sprintf("initial f%d();", n-1)
	}
	for _, c := range []struct{ name, src string }{
		{"one after another", "initial begin\n" + lines(60000, "m[#] = 1;") + "end"},
		{"each under a condition", "always @(posedge k) begin\n" + lines(50000, "if (N) m[#] = 1;") + "end"},
		{"in a loop with breaks", "initial for (int i = 0; i < 4; i++) begin\n" + lines(3000, "if (a == #) break; m[i + #] = 1;") + "end"},
		{"else if", "initial\n" + lines(30000, "if (a == #) m[#] = 1; else") + "m[0] = 2;"},
		{"else if on a loop variable", "initial for (int i = 0; i < 800; i++)\n" + lines(800, "if (i == #) m[#] = 1; else") + "m[0] = 2;"},
		{"a case on a loop variable", "initial for (int i = 0; i < 600; i++) case (i)\n" + lines(600, "#: m[i] = 1;") + "endcase"},
		{"a chain of functions", chain(60000)},
		{"a function with returns", "function automatic void f();\n" + lines(20000, "if (N == 9#) return; m[#] = 1;") + "endfunction\ninitial f();"},
		{"a function with returns that vary", "function automatic void f();\n" + lines(20000, "if (a == #) return; m[#] = 1;") + "endfunction\ninitial f();"},
		{"a case that is left", "function automatic void f(); case (a)\n" + lines(20000, "#: return;") + "endcase m[0] = 1; endfunction\ninitial f();"},
		{"else if that is left", "function automatic void f();\n" + lines(20000, "if (a == #) return; else") + "; m[0] = 1; endfunction\ninitial f();"},
		{"blocks that are left", "initial begin\n" + lines(20000, "begin : b# if (a == #) disable b#; m[#] = 1; if (N) disable b#; m[#] = 2; end") + "end"},
	} {
		src := "module top(input logic k, input int a); localparam int N = 1; int m [65536];\n" + c.src + "\nalways_ff @(posedge k) m[a] <= 1;\nendmodule"
		comp := compile(t, map[string]string{"t.sv": src})
		found := make(chan int, 1)
		go func() {
			_, ds := Elaborate(context.Background(), comp, Options{CheckAssignments: true})
			found <- len(append(ds, comp.Model().CheckStatements()...))
		}()
		select {
		case n := <-found:
			if n == 0 {
				t.Errorf("%s: no conflict", c.name)
			}
		case <-time.After(time.Minute):
			t.Fatalf("%s: not done in a minute", c.name)
		}
	}
}

// TestDriversOfManyInstances has one module whose loops take all the work there is
// for a design, and says that a conflict in another is still found.
func TestDriversOfManyInstances(t *testing.T) {
	src := "module a #(int N = 0) (); function automatic int f(int x); return x ^ N; endfunction\n"
	for i := range 8 {
		src += fmt.Sprintf(" logic [4095:0] v%d; initial for (int i = 0; i < 1000; i++) v%d[f(i)] = 1; assign v%d[4000] = 0;\n", i, i, i)
	}
	src += "endmodule\nmodule z #(int N = 0) (); logic [7:0] e; function automatic int f(int x); return x ^ N; endfunction\n initial for (int i = 0; i < 4; i++) e[f(i)] = 1;\n assign e[5] = 1;\nendmodule\nmodule top; for (genvar g = 0; g < 400; g++) a #(g) u (); z #(4) q (); endmodule"
	_, ds := elaborate(t, src, Options{})
	if len(ds) != 1 || ds[0].Code != diag.CodeMultipleDrivers {
		t.Errorf("got %+v", ds)
	}
}

// TestDriversUnderALoopVariable writes elements of e in a loop that a condition on
// its variable leaves some out of. That is the same for a procedure that is to be the only
// one to assign a variable (LRM 9.2.2.2): which elements "e[i]" stands for takes the values
// of i, and those say which are left out too.
func TestDriversUnderALoopVariable(t *testing.T) {
	for _, c := range []struct {
		body, want string // the elements written
	}{
		{"if (i < 2) e[i] = 0;", "01"},
		{"if (i < 2) ; else e[i] = 0;", "2345"},
		{"if (i < N) e[i] = 0;", "012"},
		{"if (i != N && c) e[i] = 0;", "01245"},
		{"if (i < 2 || c) e[i] = 0;", "012345"},
		{"if (c) if (i[0]) e[i] = 0;", "135"},
		{"if (i > 7) e[i] = 0;", ""},
		{"while (i < 2) e[i] = 0;", "0"}, // it does not end
		{"while (i < 2) begin e[i] = 0; break; end", "01"},
		{"case (i) 0, N: e[i] = 0; default: ; endcase", "03"},
		{"case (i) 0, N: ; default: e[i] = 0; endcase", "1245"},
		{"case (i) inside [1:2]: e[i] = 0; endcase", "12"},
		{"for (int j = 0; j < 2; j++) if (i == j) e[i + j] = 0;", "02"},
		{"for (int j = 2; j < 4; j++) if (i > j) e[i] = 0;", "345"},
		{"for (int j = 0; j < 1000; j++) if (i > j) e[i] = 0;", "12345"},
		{"for (int j = 0; j < 2; j++) if (i == 4 * j) e[i] = 0;", "04"},
		{"if (i < 1) e[2*i+:2] = 0;", "01"},
		// One that something else decides on may leave none out.
		{"if (c) break; e[i] = 0;", "012345"},
		{"if (c && i > 2) continue; e[i] = 0;", "012345"},
		// One that nothing else decides on is followed.
		{"if (i == 2) break; e[i] = 0;", "01"},
		{"e[i] = 0; if (i == 2) break;", "012"},
		{"if (i > 2) continue; e[i] = 0;", "012"},
		{"if (i == 1) continue; e[i] = 0;", "02345"},
		{"begin : b if (i == 1) disable b; e[i] = 0; end", "02345"},
		{"if (i == 2) disable p; e[i] = 0;", "01"},
		{"if (i == 2) begin if (c) continue; break; end e[i] = 0;", "01345"}, // it may go on past 2
		{"if (c) continue; if (i == 2) break; e[i] = 0;", "01345"},
		{"if (c) break; if (i == 2) break; e[i] = 0;", "01"},
		{"begin : b if (c) disable b; if (i == 2) break; end e[i] = 0;", "012345"},
		{"for (int j = 0; j < 3; j++) begin if (j == 1) break; e[i] = 0; end", "012345"},
		{"for (int j = 0; j < 3; j++) begin if (i == 2) disable p; e[i] = 0; end", "01"},
		{"while (c) begin if (i == 2) disable p; e[i] = 0; end", "01345"}, // c may be false at 2
		{"forever begin if (i == 2) disable p; e[i] = 0; if (c) break; end", "01"},
		{"fork begin if (i == 2) disable p; end join e[i] = 0;", "01"}, // the join waits for ever
		{"fork begin if (i == 2) disable p; end join_none e[i] = 0;", "012345"},
		{"for (int j = i; j < 2; j++) e[i] = 0;", "01"},
	} {
		for _, p := range []string{"initial", "always @(posedge k)", "always_comb"} {
			got := ""
			for n := range 8 {
				src := fmt.Sprintf("module m #(int N = 7) (input logic k, c); logic [7:0] e;\n assign e[%d] = 1;\n %s begin : p for (int i = 0; i < 6; i++) begin %s end end\nendmodule\nmodule top; logic k, c; m #(3) u (k, c); endmodule", n, p, c.body)
				if len(conflicts(t, src)) > 0 {
					got += fmt.Sprint(n)
				}
			}
			if got != c.want {
				t.Errorf("%s %s: writes %q, want %q", p, c.body, got, c.want)
			}
		}
	}
}

// TestDriversUnderALoopVariableAlone is the same for a variable written whole: it is
// no driver if the condition is false in each iteration.
func TestDriversUnderALoopVariableAlone(t *testing.T) {
	for _, c := range []struct {
		body string
		runs bool
	}{
		{"if (i == 5) v = 0;", true},
		{"if (i == 6) v = 0;", false},
		{"if (i == N) v = 0;", true},
		{"if (i == 2 * N) v = 0;", false},
		{"case (i) N, 9: v = 0; default: ; endcase", true},
		{"case (i) 8, 9: v = 0; default: ; endcase", false},
		{"for (int j = 0; j < 3; j++) if (i + j == 7) v = 0;", true},
		{"for (int j = 0; j < 3; j++) if (i + j == 8) v = 0;", false},
		{"for (int j = 0; j < i; j++) v = 0;", true},
		{"for (int j = i; j < 0; j++) v = 0;", false},
		{"if (i == 3) break; v = 0;", true},
		{"v = 0; if (i == 0) break;", true},
		{"if (c) break; v = 0;", true},
		{"if (i >= 0) continue; v = 0;", false},
	} {
		for _, p := range []string{"final", "always @(posedge k)", "always_latch"} {
			src := fmt.Sprintf("module m #(int N = 7) (input logic k, c); logic v;\n assign v = 1;\n %s for (int i = 0; i < 6; i++) begin %s end\nendmodule\nmodule top; logic k, c; m #(3) u (k, c); endmodule", p, c.body)
			if got, want := len(conflicts(t, src)), c.runs || p == "always_latch"; got > 1 || (got == 1) != want {
				t.Errorf("%s %s: %d conflicts, want one: %v", p, c.body, got, want)
			}
		}
	}
}

// loopDecls is what the bodies of TestDriversInLoopsWithCalls name.
const loopDecls = `class c_c; function void f(int x); endfunction function void o(output int x); x = 1; endfunction static function void s(int x); endfunction endclass
interface ifc; function automatic void f(int x); endfunction function automatic void o(output int x); x = 2; endfunction endinterface
module sub; function automatic void f(int x); endfunction function automatic void o(ref int x); x = 2; endfunction endmodule
package pk; function automatic void f(int x); endfunction function automatic void o(inout int x); x++; endfunction endpackage
module top; logic k; int n, r; int q[$]; int as[int]; mailbox #(int) mb; semaphore sm; c_c h; virtual ifc vf; sub u (); ifc fi (); logic [7:0] e;
task automatic to(output int x); x = 5; endtask task automatic cr(const ref int x); endtask task automatic tr(ref int x); endtask
function automatic void g(int a, output int b, input int d); b = a; endfunction
`

// TestDriversInLoopsWithCalls has a loop whose body does something with its variable.
// Where that changes the variable, the longest static prefix of "e[i]" is all of e (LRM
// 11.5.3). Where it cannot, as the variable is not given to an output, inout or ref
// argument (LRM 13.5, 13.5.2), the elements that the loop comes to are written.
func TestDriversInLoopsWithCalls(t *testing.T) {
	for _, c := range []struct {
		changes bool
		bodies  []string
	}{
		{true, []string{"i++;", "i = 5;", "{i} = 5;", "if (k) i += 1;", "r = (i = 4);", "i[0] = 1;", "to(i);", "tr(i);", "u.o(i);", "fi.o(i);", "vf.o(i);", "h.o(i);", "pk::o(i);",
			"g(1, i, 2);", "g(.a(1), .b(i), .d(0));", "void'($value$plusargs(\"n=%d\", i));", "r = $sscanf(\"1\", \"%d\", i);", "void'($cast(i, 3));", "r = $random(i);", "$sformat(i, \"a\");",
			"void'(as.first(i));", "void'(mb.try_get(i));", "void'(std::randomize(i));"}},
		{false, []string{"q.push_back(i);", "h.f(i);", "c_c::s(i);", "u.f(i);", "fi.f(i);", "vf.f(i);", "pk::f(i);", "cr(i);", "g(i, r, i);", "g(.b(r), .a(i), .d(i));",
			"r = $urandom(i);", "$display(i);", "r = $clog2(i);", "r = $sscanf(\"1\", \"%d\", r) + i;", "void'(mb.try_put(i));", "sm.put(i);", "as[i] = 1;", "as.delete(i);", "r = as.exists(i);",
			"begin int i; i = 3; end", "for (int i = 0; i < 2; i++) r = i;", "assert (i < 9);", "void'(randomize(r) with {r < i;});"}},
	} {
		for _, body := range c.bodies {
			for n, want := range map[int]bool{1: true, 6: c.changes} {
				src := fmt.Sprintf("%s assign e[%d] = 1; initial for (int i = 0; i < 3; i++) begin e[i] = 0; %s end\nendmodule", loopDecls, n, body)
				if got := conflicts(t, src); (len(got) == 1) != want {
					t.Errorf("%s: e[%d]: got %v, want one: %v", body, n, got, want)
				}
			}
		}
	}
}

// TestDriversInLoopsNotWorkedOut has loops whose variable has no values that are known
// before the design runs. The longest static prefix of "e[i]" is then all of e (LRM
// 11.5.3), as it is with any variable for i.
func TestDriversInLoopsNotWorkedOut(t *testing.T) {
	for _, c := range []struct {
		body  string
		whole bool
	}{
		{"for (int i = 0; i < n; i++) e[i] = 0;", true},
		{"for (int i = n; i < 3; i++) e[i] = 0;", true},
		{"for (int i = 0; i < 3; i += n) e[i] = 0;", true},
		{"for (int i = 0; i < 3 && k; i++) e[i] = 0;", true},
		{"for (int i = 0; ; i++) begin if (i == 3) break; e[i] = 0; end", true},
		{"for (int i = 0; i < 3; i++) for (int j = i; j < n; j++) e[j] = 0;", true},
		{"for (int i = 0; i < n; i++) for (int j = 0; j < i; j++) e[j] = 0;", true},
		{"for (int i = 0; i < n; i++) if (i < 3) e[i] = 0;", true},
		{"foreach (q[i]) e[i] = 0;", true},
		{"foreach (d[i]) e[i] = 0;", true},
		{"foreach (as[i]) e[i] = 0;", true},
		{"foreach (s[i]) e[i] = 0;", true},
		// What stands between a loop that is known and the write is no matter.
		{"for (int i = 0; i < n; i++) for (int j = 0; j < 3; j++) e[j] = 0;", false},
		{"for (int i = 0; i < 3; i++) for (int j = 0; j < i; j++) e[j] = 0;", false},
		{"foreach (f[i]) e[i] = 0;", false},
		{"for (int i = 0; i < 0; i += n) e[i] = 0;", false}, // it runs no iteration
	} {
		src := "module top; logic k; int n; int q[$], d[], as[int], f[3]; string s; logic [7:0] e;\n assign e[6] = 1;\n initial " + c.body + "\nendmodule"
		if got := conflicts(t, src); (len(got) == 1) != c.whole {
			t.Errorf("%s: got %v, want one: %v", c.body, got, c.whole)
		}
	}
	// A bound that is a parameter is known in each instance, and says nothing before.
	const m = "module m #(int N = 7) (); logic [7:0] e; assign e[6] = 1; initial for (int i = 0; i < N; i++) e[i] = 0; endmodule\n"
	for src, want := range map[string]int{m + "module top; m #(3) u (); endmodule": 0, m + "module top; m u (); endmodule": 1, m: 1,
		"module t #(int N) (); logic [7:0] e; assign e[0] = 1; initial for (int i = 0; i < N; i++) e[i] = 0; endmodule module top; endmodule": 0} {
		if got := conflicts(t, src); len(got) != want {
			t.Errorf("%s: got %v, want %d", src, got, want)
		}
	}
}

// TestDriversByConstantCalls has an index or bound that calls something, or names what is
// in another scope: it is constant or not by LRM 11.2.1, and one that is constant and has
// no value here says nothing.
func TestDriversByConstantCalls(t *testing.T) {
	const pre = `package pk; int k; parameter int P = 2; function automatic int g(int x); return x + k; endfunction
 function automatic int h(int x); return x + 1; endfunction endpackage
class cc; static int sk; localparam int CP = 2; static function int sf(int x); return x + 1; endfunction endclass
interface ifc #(parameter int W = 2) (); int k; endinterface
module top; typedef enum {A, B, C, D} en; typedef struct packed {logic [2:0] size; en x;} st;
 en x; st r; localparam en X = C; localparam int T[2] = '{1, 1}; localparam string S = "ab"; localparam st R = '{2, C};
 string s; int q[$], d[], f[2], k; ifc bus (); virtual ifc vb; cc ob; let L = 2; let LK = k; let LL(a) = LA(a) + LA(a); let LA(a) = a;
 function automatic int out(int a); return pk::g(a); endfunction
 function automatic int in(int a); return pk::h(a); endfunction
 function automatic int self(int a); return a > 1 ? self(a - 1) : 2; endfunction
 import "DPI-C" function int dpi(int a);
 logic [7:0] v;
`
	const (
		two     = iota // the value is 2
		varies         // all of v is written
		unknown        // constant, without a value: nothing is reported
	)
	for e, is := range map[string]int{
		"X.first() + 2": two, "x.first() + 2": two, "x.last() - 1": two, "x.num() - 2": two, "r.x.num() - 2": two, "X.prev(4)": two,
		"T.sum()": two, "(T.sum() with (item))": two, "(T.sum(y) with (y + 0))": two, "T.size()": two, "S.len()": two, "R.size": two,
		"$size(f)": two, "$bits(r.size) - 1": two, "$countones(3)": two, "pk::P": two, "cc::CP": two, "cc::sf(1)": two,
		"pk::h(1)": two, "in(1)": two, "self(3)": two, "bus.W": two, "3'(2)": two, "(type(k)'(2))": two, "int'(X inside {C, [5:7]}) + 1": two,
		"x.next()": varies, "x.prev": varies, "r.size": varies, "q.size()": varies, "q.size": varies, "d.size()": varies, "s.len()": varies,
		"$size(q)": varies, "$high(d)": varies, "$bits(q)": varies, "$bits(s)": varies, "$urandom": varies, "$urandom()": varies, "$time": varies,
		"$countones(k)": varies, "$countones($urandom)": varies, "pk::k": varies, "cc::sk": varies, "ob.sk": varies, "pk::g(1)": varies,
		"out(1)": varies, "in(k)": varies, "dpi(1)": varies, "bus.k": varies, "vb.k": varies, "int'(k)": varies, "LK": varies, "L + LK": varies,
		"(T.sum() with (item * k))": varies, "X.next(k)": varies,
		"L": unknown, "LL(1)": unknown, "vb.W": unknown, "ob.CP": unknown, "f.size()": unknown, "nowhere(1)": unknown, "nowhere": unknown,
	} {
		for form, at := range map[string][2]int{"v[%s] = 0;": {2, 1}, "for (int i = 0; i < %s; i++) v[i] = 0;": {1, 2}} {
			for k, el := range at { // written with a value of 2, and not
				src := fmt.Sprintf("%s assign v[%d] = 1;\n initial "+form+"\nendmodule", pre, el, e)
				want := 0
				if is == varies || is == two && k == 0 {
					want = 1
				}
				if got := conflicts(t, src); len(got) != want {
					t.Errorf("v[%d] beside "+form+": got %v, want %d", el, e, got, want)
				}
			}
		}
	}
	for src, want := range map[string]int{
		"module top; typedef enum {A, B, C, D} en; logic [7:0] v; initial for (en i = A; i != D; i = i.next()) v[i] = 0; assign v[3] = 1; endmodule": 0,
		"module top; typedef enum {A, B, C, D} en; logic [7:0] v; initial for (en i = A; i != D; i = i.next()) v[i] = 0; assign v[2] = 1; endmodule": 1,
		// The first value is x, and so is the condition, which is not true.
		"module top; logic [7:0] v; initial for (integer i = 'x; i < 4; i++) v[i] = 0; assign v[2] = 1; endmodule": 0,
		// What a generic interface port is connected to says whether it varies.
		"interface bi; int W; endinterface module m (interface b); logic [7:0] v; assign v[5] = 1; initial for (int i = 0; i < b.W; i++) v[i] = 0; endmodule module top; bi b (); m u (b); endmodule":                    1,
		"interface bi; parameter int W = 2; endinterface module m (interface b); logic [7:0] v; assign v[5] = 1; initial for (int i = 0; i < b.W; i++) v[i] = 0; endmodule module top; bi b (); m u (b); endmodule":      0,
		"interface bi; parameter int W = 2; endinterface module m (interface b); logic [7:0] v; assign v[5] = 1; initial for (int i = 0; i < b.W; i++) v[i] = 0; endmodule module top; bi #(6) b (); m u (b); endmodule": 1,
		"module m #(type T = int) (); T x[2]; logic [7:0] v; assign v[5] = 1; initial for (int i = 0; i < $size(x[0]); i++) v[i] = 0; endmodule module top; typedef logic [3:0] n; m #(n) u (); endmodule":               0,
		"module m #(type T = int) (); T x[2]; logic [7:0] v; assign v[5] = 1; initial for (int i = 0; i < $size(x[0]); i++) v[i] = 0; endmodule module top; m u (); endmodule":                                           1,
		"module m #(type T = int) (); T x; logic [7:0] v; assign v[5] = 1; initial for (int i = 0; i < $size(x); i++) v[i] = 0; endmodule module top; typedef int q[$]; typedef logic [3:0] n; m #(q) u (); endmodule":   1,
		"typedef int q[$]; module m #(type T = q) (); T x; logic [7:0] v; assign v[5] = 1; initial for (int i = 0; i < $size(x); i++) v[i] = 0; endmodule module top; typedef logic [3:0] n; m #(n) u (); endmodule":     0,
		"typedef int q[$]; module m #(type T = q) (); T x; logic [7:0] v; assign v[5] = 1; initial v[$size(x)] = 0; endmodule module top; typedef logic [3:0] n; m #(n) u (); endmodule":                                 0,
		"module m #(type T = int) (); T x; logic [7:0] v; assign v[5] = 1; initial for (int i = 0; i < x.num(); i++) v[i] = 0; endmodule module top; typedef enum {A, B} n; m #(n) u (); endmodule":                      0,
	} {
		if got := conflicts(t, src); len(got) != want {
			t.Errorf("%s: got %v, want %d", src, got, want)
		}
	}
}

// TestDriversInALoopThenByAParameter has a select by a parameter after one that takes two
// loops to work out, so that elaboration has the last word though the text does not end
// there.
func TestDriversInALoopThenByAParameter(t *testing.T) {
	for _, proc := range []string{"always_ff @(posedge c)", "always_comb", "always @(posedge c)", "initial"} {
		for _, body := range []string{"for (int i = 0; i < 4; i++) for (int j = 0; j <= i; j++) v[j][P]", "for (int i = 0; i < 4; i++) for (int j = i; j < 4; j++) if (i != 9) v[j][P]"} {
			for at, want := range map[string]int{"[2][1]": 1, "[2][0]": 0, "[2]": 1, "[2][3:1]": 1} {
				op := "="
				if proc == "always_ff @(posedge c)" {
					op = "<="
				}
				src := fmt.Sprintf("module m #(int P = 0) (input logic c); logic [3:0][3:0] v; assign v%s = '0;\n %s %s %s 0;\nendmodule\nmodule top; logic c; m #(1) u (c); endmodule", at, proc, body, op)
				if got := conflicts(t, src); len(got) != want {
					t.Errorf("%s: got %v, want %d", src, got, want)
				}
			}
		}
	}
	// The elements before the parameter and after it go together, and stay so where the
	// text alone is judged.
	for _, proc := range []string{"always_comb", "initial"} {
		for at, want := range map[string]int{"[1][1][2]": 1, "[1][1][1]": 0, "[2][1][1]": 0, "[1][0][2]": 0, "[1]": 1, "[3]": 0} {
			src := fmt.Sprintf("module m #(int P = 0) (); logic [3:0][3:0][3:0] v; assign v%s = '0;\n %s for (int i = 0; i < 4; i++) for (int j = 0; j < i; j++) v[j][P][i] = 0;\nendmodule\nmodule top; m #(1) u (); endmodule", at, proc)
			if got := conflicts(t, src); len(got) != want {
				t.Errorf("%s: got %v, want %d", src, got, want)
			}
		}
	}
}

// TestDriversInNestedLoops writes elements of two dimensions, where which are written
// takes both loops together.
func TestDriversInNestedLoops(t *testing.T) {
	const two = "for (int i = 0; i < 100; i++) for (int j = 0; j < 100; j++) "
	for _, c := range []struct {
		body    string
		is, not []string // elements written and not
	}{
		{two + "if (i != j) e[i][j] = 0;", []string{"[1][3]", "[99][0]", "[5]"}, []string{"[3][3]", "[0][0]", "[99][99]"}},
		{two + "if (i != j) e[j][i] = 0;", []string{"[1][3]", "[99][0]"}, []string{"[3][3]"}},
		{two + "if (!(i == 1 && j == 3)) e[i][j] = 0;", []string{"[1][4]", "[3][1]"}, []string{"[1][3]"}},
		{two + "begin if (j == i) break; e[i][j] = 0; end", []string{"[4][3]"}, []string{"[3][4]", "[3][3]"}},
		{"for (int i = 0; i < 100; i++) for (int j = 0; j < i; j++) e[i][j] = 0;", []string{"[4][3]", "[99][98]"}, []string{"[3][4]", "[3][3]"}},
		{"for (int i = 0; i < 100; i++) for (int j = i; j < 100; j++) e[i][j] = 0;", []string{"[3][4]", "[3][3]"}, []string{"[4][3]"}},
		{"for (int i = 0; i < 100; i++) e[i][i] = 0;", []string{"[3][3]"}, []string{"[3][4]"}},
		{"for (int i = 0, j = 99; i < 100; i++, j--) e[i][j] = 0;", []string{"[3][96]"}, []string{"[3][3]", "[96][4]"}},
		{"foreach (e[i, j]) if (i > j) e[i][j] = 0;", []string{"[4][3]"}, []string{"[3][4]"}},
		{"begin : b for (byte i = 0; i < 4; i++) begin if (i == 3) break; e[i][3] = 0; for (int j = 0; j < 4; j++) for (byte l = 0; l < 4; l++) if (j + l > 9) disable b; end end", []string{"[2][3]"}, []string{"[3][3]", "[2][2]"}},
		{"foreach (e[i]) e[i][N] = 0;", []string{"[4][3]"}, []string{"[3][4]"}},
	} {
		for _, p := range []string{"initial", "always @(posedge k)", "always_comb"} {
			for k, els := range [][]string{c.not, c.is} {
				for _, el := range els {
					src := fmt.Sprintf("module m #(int N = 7) (input logic k); logic [99:0] e [100];\n assign e%s = '1;\n %s %s\nendmodule\nmodule top; logic k; m #(3) u (k); endmodule", el, p, c.body)
					if got := conflicts(t, src); len(got) != k {
						t.Errorf("%s %s e%s: got %v, want %d", p, c.body, el, got, k)
					}
				}
			}
		}
	}
	// The check of the source finds the same.
	for body, want := range map[string]int{"e[i][i] = 0;": 0, "for (int j = 0; j < i; j++) e[i][j] = 0;": 0, "for (int j = 0; j < 9; j++) if (i > j) e[i][j] = 0;": 0, "for (int j = 0; j < 9; j++) if (i < j) e[i][j] = 0;": 1} {
		src := "module top; logic [9:0] e [9]; assign e[2][5] = 1; always_comb for (int i = 0; i < 9; i++) " + body + " endmodule"
		if got := conflicts(t, src); len(got) != want {
			t.Errorf("always_comb %s: got %v, want %d", body, got, want)
		}
	}
}

// TestDriversOfFunctionsByAnyProcess has an always_comb, always_latch or always_ff
// call a static function that something else in the module calls. What the function
// writes "shall not be assigned by any other process" (LRM 9.2.2.2), and a process
// is a procedure or a continuous assignment (LRM 4.3, 9.5, 10.3), such as an input
// port connection (LRM 23.3.3). Two that are neither of the three may both call it.
func TestDriversOfFunctionsByAnyProcess(t *testing.T) {
	const f = "function int f(int a); f = a; endfunction\n"
	for _, c := range []struct {
		name, src string
		process   bool
	}{
		{"initial", "initial y = f(2);", true},
		{"always", "always @(posedge k) y = f(2);", true},
		{"always @*", "always @* y = f(k);", true},
		{"final", "final y = f(2);", true},
		{"a continuous assignment", "assign y = f(2);", true},
		{"a delayed one", "assign #1 y = f(2);", true},
		{"one to a net", "wire [31:0] w; assign w = f(2);", true},
		{"one in a net declaration", "wire [31:0] w = f(2);", true},
		{"an input port", "s u (f(2));", true},
		{"an input port by name", "s u (.a(f(2)));", true},
		{"an event control", "always @(f(k)) y = 1;", true},
		{"a condition", "initial if (f(2)) y = 1;", true},
		{"a statement in a fork", "initial fork y = f(2); join", true},
		{"a procedural continuous assignment", "initial assign y = f(2);", true},
		{"through a function", "function automatic int g(int a); return f(a); endfunction initial y = g(2);", true},
		{"at the second call", "initial begin if (0) y = f(1); y = f(2); end", true},
		{"through a function that a dead call reaches first", "function automatic int g(int a); return f(a); endfunction initial begin if (0) y = g(1); y = g(2); end", true},
		{"after one that varies", "initial y = k && f(2);", true},
		{"at the ninth call, or the hundredth", "initial begin " + strings.Repeat("if (0) y = f(1); ", 99) + "y = f(2); end", true},
		{"an immediate assertion", "initial assert (f(2) == 2);", true},
		{"the action of one", "initial assert (k) y = f(2);", true},
		// Its expression, and the arguments of its action, are evaluated where it is
		// reached (LRM 16.4). slang does not look at the arguments.
		{"a deferred assertion", "initial assert #0 (f(2) == 2);", true},
		{"an argument in the action of one", "initial assert #0 (k) $display(f(2));", true},
		{"the dimension that $size asks about", "logic [7:0] w; initial y = $size(w, f(1));", true},
		{"an output argument", "initial $display(\"%d\", f(2));", true},

		{"no call", "", false},
		{"a call that is never run", "initial if (0) y = f(2);", false},
		{"through one that is never run", "function automatic int g(int a); if (0) return f(a); return 0; endfunction initial y = g(2);", false},
		{"in an operand that is left out", "initial y = 0 && f(2);", false},
		{"in a branch that is left out", "initial y = 1 ? 0 : f(2);", false},
		{"a localparam", "localparam int L = f(2);", false},
		{"a dimension", "logic [f(2):0] w; initial w = 0;", false},
		{"a generate condition", "if (f(2)) initial y = 1;", false},
		{"$bits", "initial y = $bits(f(2));", false},
		{"$typename", "initial $display($typename(f(2)));", false},
		{"$size and the like", "initial y = $size(f(2)) + $left(f(2)) + $right(f(2)) + $low(f(2)) + $high(f(2)) + $increment(f(2)) + $dimensions(f(2)) + $unpacked_dimensions(f(2));", false},
		{"type()", "initial begin var type(f(2)) w; w = 1; end", false},
		{"a hundred calls that are never run", "initial begin " + strings.Repeat("if (0) y = f(1); ", 100) + "end", false},
		// It is not evaluated when the procedure reaches it (LRM 16.14.6).
		{"a concurrent assertion", "always @(posedge k) assert property (f(2) == 1);", false},
		{"its disable iff and action", "always @(posedge k) assert property (@(posedge k) disable iff (f(1)) k) y = f(2);", false},
		{"cover property", "always @(posedge k) cover property (f(2) == 1);", false},
		{"the key of a pattern", "int w [4]; initial w = '{f(1): 2, default: 0};", false}, // constant (A.6.7.1); slang counts it
		// Set before any procedure starts, by none (LRM 6.8). slang reports it.
		{"the initial value of a variable", "int w = f(2);", false},
		{"an automatic function", "function automatic int g(int a); g = a; endfunction int w; always_comb w = g(1); initial y = g(2);", false},
	} {
		for _, p := range []string{"always_comb x = f(1);", "always_latch x = f(1);", "always_ff @(posedge k) x <= f(1);"} {
			got := conflicts(t, "module s(input int a); endmodule\nmodule top(input logic k); int x, y; "+f+p+"\n"+c.src+"\nendmodule")
			if len(got) > 1 || (len(got) == 1) != c.process {
				t.Errorf("%s beside %s: got %v, want one: %v", p, c.name, got, c.process)
			}
		}
		if got := conflicts(t, "module s(input int a); endmodule\nmodule top(input logic k); int x, y; "+f+"initial x = f(1); assign x2 = f(1); always @(posedge k) x3 = f(1); int x2, x3;\n"+c.src+"\nendmodule"); len(got) > 0 {
			t.Errorf("two that may share, %s: got %v", c.name, got)
		}
	}
}

// parameterDecides are processes over a parameter P that decides whether they assign v,
// each with whether that conflicts with the other driver of v where P is 0, 1 and 2.
var parameterDecides = []struct {
	name, body string
	want       [3]int
}{
	{"continue", "initial for (int i = 0; i < 3; i++) begin if (P) continue; v = 0; end assign v = 1;", [3]int{1, 0, 0}},
	{"break", "initial for (int i = 0; i < 3; i++) begin if (P) break; v = 0; end assign v = 1;", [3]int{1, 0, 0}},
	{"continue, in an always", "always @(posedge c) for (int i = 0; i < 3; i++) begin if (P) continue; v = 0; end assign v = 1;", [3]int{1, 0, 0}},
	{"continue, in a function", "function automatic void f(); for (int i = 0; i < 3; i++) begin if (P) continue; v = 0; end endfunction initial f(); assign v = 1;", [3]int{1, 0, 0}},
	{"one that what varies may stop too", "initial for (int i = 0; i < 3; i++) begin if (c || P > 1) continue; v = 0; end assign v = 1;", [3]int{1, 1, 0}},
	{"disable of the loop's block", "initial begin : b for (int i = 0; i < 3; i++) begin if (P) disable b; v = 0; end end assign v = 1;", [3]int{1, 0, 0}},
	{"by a case", "initial for (int i = 0; i < 3; i++) begin case (P) 1: continue; default: ; endcase v = 0; end assign v = 1;", [3]int{1, 0, 1}},
	{"in one iteration", "initial for (int i = 0; i < 2; i++) begin if (i < P) continue; v = 0; end assign v = 1;", [3]int{1, 1, 0}},
	{"in a loop beside it", "initial begin : b for (int i = 0; i < 3; i++) if (i == P + 1) disable b; v = 0; end assign v = 1;", [3]int{0, 0, 1}},
	{"return in a loop beside it", "function automatic void f(); for (int i = 0; i < 2; i++) if (i == P) return; v = 0; endfunction initial f(); assign v = 1;", [3]int{0, 0, 1}},
	{"return in a loop left before", "function automatic void f(); for (int i = 0; i < 2; i++) begin if (P) break; return; end v = 0; endfunction initial f(); assign v = 1;", [3]int{0, 1, 1}},

	{"after a return", "function automatic void f(); return; v = 0; endfunction initial f(); assign v = 1;", [3]int{}},
	{"after a return by P", "function automatic void f(); if (P == 0) return; v = 0; endfunction initial f(); assign v = 1;", [3]int{0, 1, 1}},
	{"before a return", "function automatic void f(); v = 0; return; endfunction initial f(); assign v = 1;", [3]int{1, 1, 1}},
	{"after one that varies", "function automatic void f(); if (c) return; v = 0; endfunction initial f(); assign v = 1;", [3]int{1, 1, 1}},
	{"in what varies, after a return by P", "function automatic void f(); if (c) begin if (P) return; v = 0; end endfunction initial f(); assign v = 1;", [3]int{1, 0, 0}},
	{"what a return calls", "function automatic int g(); v = 0; return 1; endfunction function automatic int f(); return g(); endfunction int x; initial x = f(); assign v = 1;", [3]int{1, 1, 1}},
	{"a call after a return", "function automatic void g(); v = 0; endfunction function automatic void f(); if (P) return; g(); endfunction initial f(); assign v = 1;", [3]int{1, 0, 0}},
	{"by a call after a return, in what has a break", "function automatic void g(); for (int i = 0; i < 3; i++) if (i == 1) break; v = 0; endfunction function automatic void f(); if (P) return; g(); endfunction initial f(); assign v = 1;", [3]int{1, 0, 0}},
	{"disable of a function", "function automatic void f(); if (P) disable f; v = 0; endfunction initial f(); assign v = 1;", [3]int{1, 0, 0}},
	{"disable of a block", "initial begin : b if (P) disable b; v = 0; end assign v = 1;", [3]int{1, 0, 0}},
	{"after the block", "initial begin begin : b if (P) disable b; end v = 0; end assign v = 1;", [3]int{1, 1, 1}},
	{"disable that a disable leaves out", "initial begin : a begin : b if (P) disable b; disable a; end v = 0; end assign v = 1;", [3]int{0, 1, 1}},
	{"in the block and after it", "initial begin begin : b if (P) disable b; v = 0; end v = 0; end if (P == 1) assign v = 1;", [3]int{0, 1, 0}},
	{"disable beside it in a fork", "initial begin : b fork disable b; v = 0; join end assign v = 1;", [3]int{1, 1, 1}},
	{"disable in the same branch of a fork", "initial begin : b fork begin disable b; v = 0; end join end assign v = 1;", [3]int{}},

	{"repeat", "initial repeat (P) v = 0; assign v = 1;", [3]int{0, 1, 1}},
	{"repeat of less than none", "initial repeat (P - 1) v = 0; assign v = 1;", [3]int{0, 0, 1}},
	{"return in a repeat", "function automatic void f(); repeat (P) return; v = 0; endfunction initial f(); assign v = 1;", [3]int{1, 0, 0}},
	{"assert", "initial assert (P) v = 0; assign v = 1;", [3]int{0, 1, 1}},
	{"else of an assert", "initial assert (P) else v = 0; assign v = 1;", [3]int{1, 0, 0}},
	{"wait", "initial wait (P) v = 0; assign v = 1;", [3]int{0, 1, 1}},

	{"generate, both run", "always_ff @(posedge c) if (P > 0) v <= c; if (P == 1) assign v = 1;", [3]int{0, 1, 0}},
	{"generate, never both", "always_ff @(posedge c) if (P > 1) v <= c; else ; if (P == 1) assign v = 1;", [3]int{}},
	{"generate, always_comb", "always_comb if (P > 1) v = c; if (P == 1) always_comb v = 1;", [3]int{}},
	{"generate, always_latch", "always_latch if (P > 1) v = c; if (P == 1) initial v = 1;", [3]int{}},
	{"generate, an instance", "always_comb if (P > 1) v = c; if (P == 1) d u (v);", [3]int{}},
	{"generate, a function", "function automatic void f(); v = 0; endfunction always_comb if (P > 1) v = c; if (P == 1) always_comb f();", [3]int{}},
	{"generate case", "always_comb if (P > 1) v = c; case (P) 1: assign v = 1; default: ; endcase", [3]int{}},
	{"generate for", "always_comb if (P > 2) v = c; for (genvar g = 0; g < 1; g++) assign v = 1;", [3]int{}},
	{"generate, by a localparam of P", "localparam int L = P + 1; always_comb if (P > 1) v = c; if (L == 2) assign v = 1;", [3]int{}},
	{"generate, nested blocks", "always_comb if (P > 1) v = c; if (1) if (P == 1) begin if (1) assign v = 1; end", [3]int{}},
	{"generate, a nested module", "module n; assign v = 1; endmodule always_comb if (P > 1) v = c; if (P == 1) n u ();", [3]int{}},
	{"generate, the always_comb in it", "if (P != 1) always_comb if (P > 2) v = c; assign v = 1;", [3]int{}},
	{"generate, there by the text", "always_comb if (P > 2) v = c; if (1) assign v = 1;", [3]int{1, 1, 1}},
	{"generate, by a localparam", "localparam int K = 2; always_comb if (P > 2) v = c; if (K == 2) always_comb v = 1;", [3]int{}},
	{"generate, else of what is there", "localparam int K = 2; always_comb if (P > 2) v = c; if (K == 3) ; else assign v = 1;", [3]int{}},
	{"generate, else by the text", "always_comb if (P > 2) v = c; if (0) ; else assign v = 1;", [3]int{1, 1, 1}},
	{"generate, by a localparam, both run", "localparam int K = 2; always_comb if (K == 2) v = c; if (K == 2) always_comb v = 1;", [3]int{1, 1, 1}},
	{"no generate", "always_comb if (P > 2) v = c; assign v = 1;", [3]int{1, 1, 1}},
}

// TestDriversThatAParameterDecides checks that a conflict is reported at just the values
// of P at which there is one, and without an instance only if there is one at all of them.
func TestDriversThatAParameterDecides(t *testing.T) {
	for _, c := range parameterDecides {
		every := 1
		for p, want := range c.want {
			every = min(every, want)
			for _, def := range []string{"", " = 0", " = 1"} {
				src := fmt.Sprintf("module d (output logic o); assign o = 1; endmodule\nmodule m #(int P%s) (input logic c); logic v;\n %s\nendmodule\nmodule top; logic c; m #(%d) u (c); endmodule", def, c.body, p)
				if got := conflicts(t, src); len(got) != want {
					t.Errorf("%s, P%s, given %d: got %v, want %d", c.name, def, p, got, want)
				}
			}
		}
		for _, def := range []string{"", " = 0", " = 1"} {
			comp := compile(t, map[string]string{"t.sv": fmt.Sprintf("module d (output logic o); assign o = 1; endmodule\nmodule m #(int P%s) (input logic c); logic v;\n %s\nendmodule", def, c.body)})
			if got := len(comp.Model().CheckStatements()); got > every {
				t.Errorf("%s, P%s, the source alone: got %d, want at most %d", c.name, def, got, every)
			}
		}
	}
}

// TestDriversThatAConstantConfigures has a constant that no instance overrides say which of
// two drivers there is. Its value decides that as that of a parameter does, so what it keeps
// from being run is no driver beside a generate block, and is one beside another procedure,
// where the text shows both (LRM 9.2.2.2, 27.5).
func TestDriversThatAConstantConfigures(t *testing.T) {
	for _, c := range []struct {
		name, body string
		want       [2]int // with EN 0 and 1
	}{
		{"one or the other", "always_comb if (EN) v = x; if (!EN) assign v = 0;", [2]int{}},
		{"always_ff", "always_ff @(posedge c) if (EN) v <= x; if (!EN) assign v = 0;", [2]int{}},
		{"always_latch", "always_latch if (EN) v = x; if (!EN) always_comb v = 0;", [2]int{}},
		{"in the else", "always_comb if (EN) v = x; if (EN) ; else assign v = 0;", [2]int{}},
		{"by an instance", "always_comb if (EN) v = x; if (!EN) d u (v);", [2]int{}},
		{"by a function", "function automatic void f(); v = x; endfunction always_comb if (EN) f(); if (!EN) assign v = 0;", [2]int{}},
		{"case generate", "always_comb if (EN) v = x; case (EN) 0: assign v = 0; default: ; endcase", [2]int{}},
		{"case generate with the constant as an item", "always_comb if (EN) v = x; case (1'b0) EN: assign v = 0; default: ; endcase", [2]int{}},
		{"generate loop", "always_comb if (EN) v = x; for (genvar i = EN; i < 1; i++) assign v = 0;", [2]int{}},
		{"in a block that is there by the text", "always_comb if (EN) v = x; if (1) begin : g if (!EN) begin : h assign v = 0; end end", [2]int{}},
		{"through another constant", "localparam int M = EN ? 4 : 2; always_comb if (EN) v = x; if (M == 2) assign v = 0;", [2]int{}},
		{"through a function", "function automatic bit off(); return !EN; endfunction always_comb if (EN) v = x; if (off()) assign v = 0;", [2]int{}},
		{"the process in the block", "if (!EN) begin always_comb if (EN) v = x; end assign v = 0;", [2]int{}},
		// Both are run.
		{"both", "always_comb if (EN) v = x; if (EN) assign v = 0;", [2]int{0, 1}},
		{"both, off", "always_comb if (!EN) v = x; if (!EN) assign v = 0;", [2]int{1, 0}},
		{"one always", "always_comb v = x; if (!EN) assign v = 0;", [2]int{1, 0}},
		{"both, case generate", "always_comb if (EN) v = x; case (EN) 1: assign v = 0; default: ; endcase", [2]int{0, 1}},
		{"both, generate loop", "always_comb if (EN) v = x; for (genvar i = 0; i < EN; i++) assign v = 0;", [2]int{0, 1}},
		// The text shows both.
		{"two procedures", "always_ff @(posedge c) if (EN) v <= x; always_ff @(posedge c) if (!EN) v <= 0;", [2]int{1, 1}},
		{"no generate block", "always_comb if (EN) v = x; assign v = 0;", [2]int{1, 1}},
		{"a block that literals decide", "always_comb if (EN) v = x; if (1) assign v = 0;", [2]int{1, 1}},
		{"a block that nothing decides", "always_comb if (EN) v = x; begin : g assign v = 0; end", [2]int{1, 1}},
	} {
		for en, want := range c.want {
			for name, src := range map[string]string{
				"package": fmt.Sprintf("package cfg; localparam bit EN = %d; endpackage\nmodule d (output logic o); assign o = 1; endmodule\nmodule top(input logic c, x); logic v; %s\nendmodule", en, strings.ReplaceAll(c.body, "EN", "cfg::EN")),
				"import":  fmt.Sprintf("package cfg; localparam bit EN = %d; endpackage\nmodule d (output logic o); assign o = 1; endmodule\nmodule top import cfg::*; (input logic c, x); logic v; %s\nendmodule", en, c.body),
				"macro":   fmt.Sprintf("`define EN 1'b%d\nmodule d (output logic o); assign o = 1; endmodule\nmodule top(input logic c, x); logic v; %s\nendmodule", en, strings.ReplaceAll(c.body, "EN", "`EN")),
				"module":  fmt.Sprintf("module d (output logic o); assign o = 1; endmodule\nmodule top(input logic c, x); logic v; localparam bit EN = %d; %s\nendmodule", en, c.body),
				"enum":    fmt.Sprintf("module d (output logic o); assign o = 1; endmodule\nmodule top(input logic c, x); logic v; typedef enum bit {EN = %d} e; %s\nendmodule", en, c.body),
			} {
				if name == "package" && strings.Contains(c.name, "nothing decides") {
					continue
				}
				if got := conflicts(t, src); len(got) != want {
					t.Errorf("%s, %s, EN %d: got %v, want %d", c.name, name, en, got, want)
				}
			}
		}
	}
}

// TestDriversInLoopsOverOutsideVariables has a for loop over a variable declared before it
// (LRM 12.7.1), which has no scope of its own. How often it runs varies, so what is in it
// counts, with the elements that the loops around and in it come to.
func TestDriversInLoopsOverOutsideVariables(t *testing.T) {
	const outer, inner = "for (j = 0; j < 4; j = j + 1) ", "for (int i = 0; i < 4; i++) "
	for _, c := range []struct {
		name, body string
		want       bool
	}{
		{"around", outer + inner + "m[i][i] = d; | m[1][3]", false},
		{"around, one it writes", outer + inner + "m[i][i] = d; | m[2][2]", true},
		{"inside", inner + outer + "m[i][i] = d; | m[1][3]", false},
		{"inside, one it writes", inner + outer + "m[i][i] = d; | m[2][2]", true},
		{"around two", outer + inner + "for (int k = 0; k < i; k++) v[k] = d; | v[3]", false},
		{"around two, one it writes", outer + inner + "for (int k = 0; k < i; k++) v[k] = d; | v[2]", true},
		{"between two", inner + outer + "for (int k = 0; k < i; k++) v[k] = d; | v[3]", false},
		{"between two, one it writes", inner + outer + "for (int k = 0; k < i; k++) v[k] = d; | v[2]", true},
		{"inside two", inner + "for (int k = 0; k < i; k++) " + outer + "v[k] = d; | v[3]", false},
		{"inside two, one it writes", inner + "for (int k = 0; k < i; k++) " + outer + "v[k] = d; | v[2]", true},
		{"two of them", outer + "for (n = 0; n < 4; n = n + 1) " + inner + "m[i][i] = d; | m[1][3]", false},
		{"its own variable", outer + "v[j] = d; | v[3]", true},
		{"its own variable and another", outer + inner + "m[i][j] = d; | m[1][3]", true},
		{"foreach", outer + "foreach (m[i]) m[i][i] = d; | m[1][3]", false},
		{"foreach, one it writes", outer + "foreach (m[i]) m[i][i] = d; | m[3][3]", true},
		{"a continue in it", outer + inner + "begin if (i == 2) continue; m[i][i] = d; end | m[1][1]", true},
		{"a break of it", inner + outer + "begin if (j == 2) break; m[i][i] = d; end | m[1][3]", false},
		{"no control", "for (;;) begin " + inner + "m[i][i] = d; if (d) break; end | m[1][3]", false},
		{"no control, one it writes", "for (;;) begin " + inner + "m[i][i] = d; if (d) break; end | m[1][1]", true},
		{"a condition on another loop", inner + "for (j = 0; i < 2; j = j + 1) begin m[i][i] = d; break; end | m[1][1]", true},
		{"one over the variable of another loop", inner + "for (; i < 3; i = i + 1) v[i] = d; | v[3]", true},
	} {
		body, target, _ := strings.Cut(c.body, " | ")
		src := func(kind string) string {
			return "module top(input logic c, d); logic [3:0] m [4]; logic [3:0] v; integer j, n;\n" + kind + body + "\nassign " + target + " = d;\nendmodule"
		}
		for _, kind := range []string{"always_comb ", "always_latch ", "always_ff @(posedge c) ", "always @(posedge c) ", "initial ", "final "} {
			if got := conflicts(t, src(kind)); (len(got) > 0) != c.want {
				t.Errorf("%s, %s: got %v, want %v", c.name, kind, got, c.want)
			}
		}
		fn := "function automatic void f(); " + body + " endfunction "
		if got := conflicts(t, strings.Replace(src(""), body, fn+"always_comb f();", 1)); (len(got) > 0) != c.want {
			t.Errorf("%s, in a function: got %v, want %v", c.name, got, c.want)
		}
	}
	// A condition that constants and the loops around it decide says whether it is run.
	for body, want := range map[string]int{
		"initial for (j = 0; P > 3; j = j + 1) v = d; assign v = 1;":                                                    0,
		"initial for (j = 0; P > 1; j = j + 1) v = d; assign v = 1;":                                                    1,
		"initial for (int i = 0; i < 4; i++) for (j = 0; i > 5; j = j + 1) v = d; assign v = 1;":                        0,
		"initial for (int i = 0; i < 4; i++) for (j = 0; i > 2; j = j + 1) begin v[i] = d; break; end assign v[1] = 1;": 0,
		"initial for (int i = 0; i < 4; i++) for (j = 0; i > 2; j = j + 1) begin v[i] = d; break; end assign v[3] = 1;": 1,
	} {
		if got := conflicts(t, "module top(input logic d); parameter P = 2; logic [3:0] v; integer j; "+body+" endmodule"); len(got) != want {
			t.Errorf("%s: got %v, want %d", body, got, want)
		}
	}
}

// TestDriversOfRegistersInLoops has a loop leave an element to another process, as shift
// registers and matrices do (LRM 9.2.2.4, 11.5.3), and what constants alone keep from being
// run, which counts beside a procedure written separately.
func TestDriversOfRegistersInLoops(t *testing.T) {
	for _, c := range []struct {
		body string
		want int
	}{
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) if (i < 3) v[i] <= v[i+1]; always_ff @(posedge c) v[3] <= d;", 0},
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) if (i < 3) v[i] <= v[i+1]; always_ff @(posedge c) v[2] <= d;", 1},
		{"always_ff @(posedge c) for (int i = 0; i < N; i++) if (i < N-1) v[i] <= v[i+1]; always_ff @(posedge c) v[N-1] <= d;", 0},
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) begin if (i == 0) continue; v[i] <= v[i-1]; end assign v[0] = d;", 0},
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) begin if (i == 0) continue; v[i] <= v[i-1]; end assign v[1] = d;", 1},
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) for (int j = i; j < 4; j++) if (i != j) m[i][j] <= d; assign m[1][1] = d;", 0},
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) for (int j = i; j < 4; j++) if (i != j) m[i][j] <= d; assign m[1][2] = d;", 1},
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) for (int j = 0; j <= i; j++) if (i == j) m[i][j] <= d; assign m[2][1] = d;", 0},
		{"always_comb for (int i = 0, j = 3; i < 4; i++, j--) if (i != 0) v[j] = d; assign v[3] = d;", 0},
		{"always_comb for (int l = 0; l < 2; l++) for (int i = 0; i < (N >> l); i++) if (l > 0) w[(1 << l) + i] = d; assign w[1] = d;", 0},
		{"always_comb for (int l = 1; l < 8; l <<= 1) if (l != 1) w[l] = d; assign w[1] = d;", 0},
		{"always_comb for (int i = 0; i < 4; i++) for (int j = 0; j < i; j++) begin if (j == 0) continue; v[j] = d; end assign v[0] = d;", 0},
		{"always_comb for (int i = 0; i < 4; i++) for (int j = 0; j < 4 - i; j++) case (i) 0: ; default: v[j] = d; endcase assign v[3] = d;", 0},
		{"always_comb foreach (m[i, j]) if (i != j) m[i][j] = d; assign m[1][1] = 0;", 0},
		{"function automatic void f(); for (int i = 0; i < 4; i++) if (i != 0) v[i] = d; endfunction always_comb f(); assign v[0] = 0;", 0},
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) for (int j = i + 1; j < 4; j++) m[i][P] <= d; assign m[3] = '0;", 0},
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) for (int j = i + 1; j < 4; j++) m[i][P] <= d; assign m[2] = '0;", 1},
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) if (i != 3) m[i][P] <= d; assign m[3] = '0;", 0},
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) if (i < P) v[i] <= d; assign v[P] = 0;", 0},
		// What varies leaves nothing out.
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) if (m[i][0]) v[i] <= d; always_ff @(posedge c) v[3] <= d;", 1},
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) begin if (m[i][0]) break; v[i] <= d; end always_ff @(posedge c) v[3] <= d;", 1},
		{"always_ff @(posedge c) for (int i = 0; i < 4; i++) if (i < 3 || d) v[i] <= d; always_ff @(posedge c) v[3] <= d;", 1},
		// Nor do constants alone.
		{"always_comb for (int i = 0; i < 4; i++) if (N == 3) v[i] = d; assign v[1] = 0;", 1},
		{"always_comb for (int i = 0; i < 4; i++) begin if (N == 4) continue; v[i] = d; end assign v[1] = 0;", 1},
		{"always_comb for (int i = 0; i < 4; i++) begin continue; v[i] = d; end assign v[1] = 0;", 1},
		{"always_comb for (int i = 0; i < 4; i++) begin if (i == 2) continue; if (N == 3) v[i] = d; end assign v[1] = 0;", 1},
		{"always_comb for (int i = 0; i < 4; i++) begin if (i == 2) continue; if (N == 3) v[i] = d; end assign v[2] = 0;", 0},
		{"always_comb for (int i = 0; i < 4; i++) if (i == 7) d2 = d; assign d2 = 0;", 1}, // it is all of d2, whatever i is
	} {
		src := "module top #(int P = 1) (input logic c, d); logic [3:0][3:0] m; logic [3:0] v; logic [7:0] w; logic d2; localparam int N = 4;\n" + c.body + "\nendmodule"
		if got := conflicts(t, src); len(got) != c.want {
			t.Errorf("%s: got %v, want %d", c.body, got, c.want)
		}
	}
}

// TestDriversConfiguredByMacros has a macro give all or a part of the condition of a generate
// block, which takes its text to see what is there.
func TestDriversConfiguredByMacros(t *testing.T) {
	for _, c := range []struct {
		define, proc, gen string
		want              int
	}{
		{"EN 0", "`EN", "!`EN", 0},
		{"EN 1", "`EN", "`EN", 1},
		{"OP <", "2 `OP 1", "1 `OP 2", 0},
		{"NOT !", "`NOT 1", "`NOT 0", 0},
		{"B(a) (a)", "`B(0)", "`B(1)", 0},
		{"NZ(a) a != 0", "`NZ(0)", "`NZ(3)", 0},
		{"EN 0", "0", "1", 1},
	} {
		src := fmt.Sprintf("`define %s\nmodule top(input logic x); logic v; always_comb if (%s) v = x; if (%s) assign v = 0; endmodule", c.define, c.proc, c.gen)
		if got := conflicts(t, src); len(got) != c.want {
			t.Errorf("%s: got %v, want %d", src, got, c.want)
		}
	}
}

// TestDriversBesideWhatIsNotFound has an index, a bound or a condition name something of an
// interface, a module or a type that there is not. That is reported, and as no one can tell
// what it is, nothing follows from it.
func TestDriversBesideWhatIsNotFound(t *testing.T) {
	for _, c := range []struct {
		src  string
		want int
	}{
		{"module m(bi b); logic [7:0] e; assign e[7] = 1; always_comb for (int i = 0; i < b.W; i++) e[i] = 0; endmodule", 0},
		{"module m(bi b); logic [7:0] e; assign e[7] = 1; always_comb for (int i = b.S; i < 8; i += b.D) e[i] = 0; endmodule", 0},
		{"module m(bi b); logic [7:0] e; assign e[7] = 1; always_comb for (int i = 0; i < 8; i++) if (i < b.W) e[i] = 0; endmodule", 0},
		{"module m(bi b); logic [7:0] e; assign e[7] = 1; assign e[b.W] = 0; endmodule", 0},
		{"module m(bi.mp b); logic [7:0] e; assign e[7] = 1; initial e[b.c.W] = 0; endmodule", 0},
		{"module m(bi b); logic [7:0] e; assign e[7] = 1; initial e[b.f(1)] = 0; endmodule", 0},
		{"module m; logic [7:0] e; k u(); assign e[7] = 1; assign e[u.W] = 0; endmodule", 0},
		{"module m; logic [7:0] e; k u(); assign e[7] = 1; always_comb for (int i = 0; i < u.W; i++) e[i] = 0; endmodule", 0},
		{"module m; logic [7:0] e; virtual bi v; assign e[7] = 1; initial e[v.W] = 0; endmodule", 0},
		{"module m; logic [7:0] e; foo_t v; assign e[7] = 1; initial e[v.W] = 0; endmodule", 0},
		{"interface bi; ci c(); endinterface module m(bi b); logic [7:0] e; assign e[7] = 1; initial e[b.c.W] = 0; endmodule", 0},
		// What does not rest on it is.
		{"module m(bi b); logic [7:0] e; assign e = 1; always_comb for (int i = 0; i < b.W; i++) e[i] = 0; endmodule", 1},
		{"module m(bi b); logic [7:0] e; assign e[7] = 1; assign e[7] = b.W; endmodule", 1},
		// A variable that is found varies.
		{"interface bi; int W; endinterface module m(bi b); logic [7:0] e; assign e[7] = 1; always_comb for (int i = 0; i < b.W; i++) e[i] = 0; endmodule", 1},
		{"interface bi; int W; endinterface module m(interface b); logic [7:0] e; assign e[7] = 1; assign e[b.W] = 0; endmodule module top; bi i(); m u(i); endmodule", 1},
		{"interface bi; struct {int x;} s; endinterface module m(bi b); logic [7:0] e; assign e[7] = 1; assign e[b.s.x] = 0; endmodule", 1},
	} {
		comp := compile(t, map[string]string{"t.sv": c.src})
		_, ds := Elaborate(context.Background(), comp, Options{})
		got := 0
		for _, d := range append(ds, comp.Model().CheckStatements()...) {
			if d.Code == diag.CodeMultipleDrivers {
				got++
			}
		}
		if got != c.want {
			t.Errorf("%s: got %d, want %d", c.src, got, c.want)
		}
	}
}

// TestDriversOutsideDesignElements has procedures where none may be (LRM 3.12.1), as while a
// file is typed: what they do is judged as in a module.
func TestDriversOutsideDesignElements(t *testing.T) {
	for _, body := range []string{
		"initial begin disable foo; v = 0; end",
		"initial begin : b disable b; v = 0; end",
		"initial begin : b forever begin #1; disable b; end end",
		"initial begin begin : b forever #1; end v = 0; end always @(v) disable b;",
		"initial begin begin : b forever #1; end v = 0; end always @(v) disable p.b;",
		"initial begin return; v = 0; end",
		"initial begin break; v = 0; end",
		"initial for (int i = 0; i < 3; i++) begin if (i == 1) continue; w[i][i] = 0; end",
		"initial for (j = 0; j < 3; j++) for (int i = 0; i < 3; i++) w[i][i] = 0;",
		"function void f(); disable f; v = 0; endfunction initial f();",
		"function void f(); return; endfunction always_comb begin f(); v = 0; end",
		"always_ff @(posedge v) begin fork : k begin disable k; v = 0; end join end",
		"initial begin k.t(); u.b.v = 0; disable u.b; wait (v) v = 0; end",
		"process q; initial begin fork begin q = process::self(); forever #1; end join v = 0; end final q.kill();",
	} {
		const decls = "logic v; logic [3:0] w [4]; integer j; assign v = 1; assign w[1][2] = 1; "
		for _, src := range []string{
			decls + body,
			"package p; " + decls + body + " endpackage",
			"modul m; " + decls + body + " endmodule",
			decls + "module m; endmodule " + body,
			"interface i; " + decls + body + " endinterface",
			"program p; " + decls + body + " endprogram",
			"checker k; " + decls + body + " endchecker",
			"class c; " + decls + body + " endclass",
			"module m; module n; " + decls + body + " endmodule endmodule",
			"module m; " + decls + "clocking cb @(v); " + body + " endclocking endmodule",
			"module m; if (1) begin " + decls + body, // unfinished
		} {
			toks, _ := preprocessor.Preprocess("t.sv", src, nil)
			file, _ := parser.Parse("t.sv", toks)
			comp := sema.NewCompilation(sema.Options{})
			comp.AddFile(file)
			comp.Model().CheckStatements()
			Elaborate(context.Background(), comp, Options{CheckAssignments: true})
		}
	}
	comp := sema.NewCompilation(sema.Options{})
	toks, _ := preprocessor.Preprocess("t.sv", "logic v;\nassign v = 1;\ninitial begin disable foo; v = 0; end", nil)
	file, _ := parser.Parse("t.sv", toks)
	comp.AddFile(file)
	if ds := comp.Model().CheckStatements(); !slices.ContainsFunc(ds, func(d diag.Diagnostic) bool { return d.Code == diag.CodeMultipleDrivers }) {
		t.Errorf("a conflict outside a module: got %v", ds)
	}
}

// TestDriversInAForeachInOrder has a foreach go "from 5 to 1" over [5:1] (LRM 12.7.3),
// which says what a break leaves out.
func TestDriversInAForeachInOrder(t *testing.T) {
	for _, c := range []struct {
		dim, el string
		want    int
	}{{"[3:0]", "3", 1}, {"[3:0]", "2", 1}, {"[3:0]", "1", 0}, {"[3:0]", "0", 0}, {"[0:3]", "0", 1}, {"[0:3]", "1", 0}, {"[0:3]", "3", 0}} {
		src := fmt.Sprintf("module top; logic %s v; assign v[%s] = 0;\n initial foreach (v[i]) begin if (i == 1) break; v[i] = 1; end\nendmodule", c.dim, c.el)
		if got := conflicts(t, src); len(got) != c.want {
			t.Errorf("%s: got %v, want %d", src, got, c.want)
		}
	}
}
