package elab

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/sema"
)

// repeatedInstances is a hierarchy with the shape of a many-core design: depth
// levels, each instantiating the next fanout times (twice with the same
// parameters and once with different ones), and a generate loop at every level.
// It has far more instances than distinct (module, parameters) pairs, which is
// what elaboration cost should follow.
func repeatedInstances(depth, fanout int) string {
	var b strings.Builder
	b.WriteString("module leaf #(parameter int W = 8)(input logic [W-1:0] a, output logic [W-1:0] y);\n  assign y = ~a;\nendmodule\n")
	for d := depth; d >= 1; d-- {
		next := "leaf"
		if d < depth {
			next = fmt.Sprintf("level%d", d+1)
		}
		fmt.Fprintf(&b, `module level%[1]d #(parameter int W = 8, parameter int N = %[2]d)(input logic [W-1:0] a, output logic [W-1:0] y);
  logic [W-1:0] t [N+1];
  assign t[0] = a;
  for (genvar i = 0; i < N; i++) begin : g
    %[3]s #(.W(W)) u (.a(t[i]), .y(t[i+1]));
  end
  logic [W:0] wide;
  assign wide = {1'b0, a};
  %[3]s #(.W(W + 1)) other (.a(wide), .y());
  assign y = t[N];
endmodule
`, d, fanout, next)
	}
	b.WriteString("module top(input logic [7:0] a, output logic [7:0] y);\n  level1 u (.a(a), .y(y));\nendmodule\n")
	return b.String()
}

// countNodes is the number of instances and blocks in the elaborated design.
func countNodes(d *Design) int {
	n := 0
	d.Walk(func(*Node) bool { n++; return true })
	return n
}

// BenchmarkElaborateRepeatedInstances measures elaboration where the instance
// count grows much faster than the number of distinct specializations.
func BenchmarkElaborateRepeatedInstances(b *testing.B) {
	for _, c := range []struct{ depth, fanout int }{{3, 6}, {3, 10}, {4, 6}} {
		src := repeatedInstances(c.depth, c.fanout)
		b.Run(fmt.Sprintf("depth%d_fanout%d", c.depth, c.fanout), func(b *testing.B) {
			b.ReportAllocs()
			var nodes int
			for range b.N {
				d, ds := elaborate(b, src, Options{})
				if len(ds) > 0 {
					b.Fatal(ds)
				}
				nodes = countNodes(d)
			}
			b.ReportMetric(float64(nodes), "nodes")
		})
	}
}

// repeatedBusInstances is repeatedInstances for a bus fabric: every level takes
// an interface port, declares the interface for its own children, and connects
// them to it, as an AXI or APB interconnect of many identical tiles does.
func repeatedBusInstances(depth, fanout int) string {
	var b strings.Builder
	b.WriteString(`interface bus #(parameter int AW = 32, parameter int DW = 64)(input logic clk);
  logic [AW-1:0] addr; logic [DW-1:0] data;
  modport m(output addr, output data);
  modport s(input addr, input data);
endinterface
module leaf(bus.s b); localparam int W = $bits(b.data); logic [W-1:0] r; endmodule
`)
	for d := depth; d >= 1; d-- {
		next := "leaf"
		if d < depth {
			next = fmt.Sprintf("level%d", d+1)
		}
		fmt.Fprintf(&b, `module level%[1]d(bus.s b);
  localparam int W = $bits(b.data);
  bus #(.DW(W)) inner(1'b0);
  for (genvar i = 0; i < %[2]d; i++) begin : g
    %[3]s u (.b(inner));
  end
  %[3]s other (.b(inner));
endmodule
`, d, fanout, next)
	}
	b.WriteString("module top(input logic clk);\n  bus #(.DW(128)) b(clk);\n  level1 u (.b(b));\n  level1 v (.b(b));\nendmodule\n")
	return b.String()
}

// BenchmarkElaborateRepeatedBusInstances is BenchmarkElaborateRepeatedInstances
// with interface ports, and with sharing turned off for comparison.
func BenchmarkElaborateRepeatedBusInstances(b *testing.B) {
	src := repeatedBusInstances(4, 6)
	for _, disable := range []bool{false, true} {
		b.Run(fmt.Sprintf("disable=%v", disable), func(b *testing.B) {
			b.ReportAllocs()
			var nodes int
			for range b.N {
				d, ds := elaborate(b, src, Options{DisableSharing: disable})
				if len(ds) > 0 {
					b.Fatal(ds)
				}
				nodes = countNodes(d)
			}
			b.ReportMetric(float64(nodes), "nodes")
		})
	}
}

func TestSharingBusFabricMatches(t *testing.T) {
	if copied := compareSharing(t, "bus", repeatedBusInstances(4, 6), Options{CheckAssignments: true}); copied == 0 {
		t.Error("no bodies were copied")
	}
}

// incrementalDesign is a top over tiles tiles, each in a file of its own,
// holding a few leaves. With names "down", each tile also connects a leaf to a
// member of an interface instance of its own ("ifc.d", a name into another
// instance below it), as designs with local interfaces do; with "absolute",
// every fourth also connects one to a signal of the top ("top.cfg"), as
// testbenches do.
func incrementalDesign(tiles int, names string) map[string]string {
	files := map[string]string{
		"leaf.sv": "interface lb; logic [7:0] d; endinterface\nmodule leaf #(parameter int W = 8)(input logic [W-1:0] a, output logic [W-1:0] y); assign y = ~a; endmodule\n",
	}
	var top strings.Builder
	top.WriteString("module top; logic [7:0] cfg;\n")
	for i := range tiles {
		conn := ".a(t[0])"
		if names != "none" {
			conn = ".a(ifc.d)"
		}
		far := ""
		if names == "absolute" && i%4 == 0 {
			far = "  leaf far (.a(top.cfg), .y());\n"
		}
		files[fmt.Sprintf("tile%03d.sv", i)] = fmt.Sprintf(`module tile%[1]d #(parameter int W = 8);
  lb ifc ();
  logic [W-1:0] t [4];
  leaf #(.W(W)) u0 (%[2]s, .y(t[1]));
  for (genvar i = 1; i < 3; i++) begin : g
    leaf #(.W(W)) u (.a(t[i]), .y(t[i+1]));
  end
%[3]sendmodule
`, i, conn, far)
		fmt.Fprintf(&top, "  tile%d u%d ();\n", i, i)
	}
	top.WriteString("endmodule\n")
	files["top.sv"] = top.String()
	return files
}

// BenchmarkElaborateIncremental measures elaborating again after an edit of
// one tile, with what the elaboration before found (Options.Previous), as an
// editor does on every change. reused is the share of the nodes taken over.
func BenchmarkElaborateIncremental(b *testing.B) {
	for _, names := range []string{"none", "down", "absolute"} {
		b.Run("names="+names, func(b *testing.B) {
			srcs := incrementalDesign(64, names)
			ed := newEditor(srcs)
			edited := "tile007.sv"
			before, after := srcs[edited], strings.Replace(srcs[edited], "endmodule", "logic zz; endmodule", 1)
			opts := Options{Tops: []string{"top"}, CheckAssignments: true}
			files := map[string]*ast.File{}
			for _, text := range []string{before, after} {
				ed.srcs[edited] = text
				ed.files()
				files[text] = ed.trees[edited]
			}
			comp := sema.NewCompilation(sema.Options{})
			for _, f := range ed.files() {
				comp.AddFile(f)
			}
			prev, _ := Elaborate(context.Background(), comp, opts)
			b.ReportAllocs()
			b.ResetTimer()
			var reused, nodes int
			for i := range b.N {
				text := before
				if i%2 == 0 {
					text = after
				}
				ed.srcs[edited] = text
				ed.trees[edited] = files[text]
				next := sema.NewCompilationFrom(comp, sema.Options{})
				for _, f := range ed.files() {
					next.AddFile(f)
				}
				old := map[*Node]bool{}
				b.StopTimer()
				prev.Walk(func(n *Node) bool { old[n] = true; return true })
				b.StartTimer()
				o := opts
				o.Previous = prev
				d, _ := Elaborate(context.Background(), next, o)
				b.StopTimer()
				reused, nodes = 0, 0
				d.Walk(func(n *Node) bool {
					nodes++
					if old[n] {
						reused++
					}
					return true
				})
				b.StartTimer()
				prev, comp = d, next
			}
			b.ReportMetric(float64(reused)/float64(max(nodes, 1)), "reused")
		})
	}
}
