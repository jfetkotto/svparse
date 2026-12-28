package elab

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// nestedDriverRows are variables that a nested module writes (LRM 23.4) and
// something else drives, where a generate construct (LRM 27.4, 27.5) or a bind
// directive (LRM 23.11) decides whether the module has an instance. want is the
// lines of what elaboration reports: what CheckStatements does is not in it.
var nestedDriverRows = []nestedRow{
	{"a loop of two", "module top; int v;\n module i; assign v = 1; endmodule\n for (genvar g = 0; g < 2; g++) begin : l i u(); end\n assign v = 2;\nendmodule", []int{4}, ""},
	{"a loop of one", "module top; int v;\n module i; assign v = 1; endmodule\n for (genvar g = 0; g < 1; g++) begin : l i u(); end\n assign v = 2;\nendmodule", []int{4}, ""},
	{"a loop of none", "module top; int v;\n module i; assign v = 1; endmodule\n for (genvar g = 0; g < 0; g++) begin : l i u(); end\n assign v = 2;\nendmodule", nil, ""},
	{"a genvar declared before the loop", "module top; int v;\n module i; assign v = 1; endmodule\n genvar g; generate for (g = 0; g < 2; g++) i u(); endgenerate\n assign v = 2;\nendmodule", []int{4}, ""},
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
	{"an array of instances", "module top; int v;\n module i; assign v = 1; endmodule\n if (1) i u [2] ();\n assign v = 2;\nendmodule", []int{4}, ""},
	{"once with CheckStatements", "module top; int v;\n module i; assign v = 1;\n assign v = 2; endmodule\n if (1) i u();\n assign v = 3;\nendmodule", []int{5}, "slang reports line 3 too, as CheckStatements does"},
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

// TestNestedDriversCostNothingWithoutNested requires no work for designs that
// have no nested element, or only ones that CheckStatements can place.
func TestNestedDriversCostNothingWithoutNested(t *testing.T) {
	for _, src := range []string{
		"module top; int v; if (1) assign v = 1; assign v = 2; endmodule",
		"module top; int v; module i; assign v = 1; endmodule i u(); assign v = 2; endmodule",
		"module top; module i; int v; assign v = 1; endmodule if (1) i u(); endmodule",
	} {
		m := compile(t, map[string]string{"t.sv": src}).Model()
		if m.NestedDrivers(func() bool { return false }) != nil {
			t.Errorf("%s: something to judge", src)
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
