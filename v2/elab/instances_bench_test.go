package elab

import (
	"fmt"
	"strings"
	"testing"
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
