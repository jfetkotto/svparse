package elab

import (
	"fmt"
	"strings"
	"testing"
)

// BenchmarkConstantCase runs a constant function with a case statement in a
// loop, a case of thousands of items in a function and in a generate, and
// "inside" in a loop: the expressions are bound once, and a long case takes time
// in proportion to its length.
func BenchmarkConstantCase(b *testing.B) {
	loop := func(open, items, end string) string {
		return `module m; function automatic int f(); int n; n = 0;
  for (int i = 0; i < 20000; i++) begin logic [3:0] a; a = i; ` + open + items + end + ` end
  return n; endfunction localparam int V = f(); endmodule`
	}
	items := "0: n += 1; 1, 2, 3: n += 2; 4: n += 3; 8: n += 4; default: n += 5;"
	var long strings.Builder
	for i := range 5000 {
		fmt.Fprintf(&long, "16'd%d: r = %d;\n", i, i)
	}
	for _, c := range []struct{ name, src string }{
		{"case", loop("case (a) ", items, " endcase")},
		{"caseSum", loop("case (a + 4'd1) ", items, " endcase")},
		{"casez", loop("casez (a) ", "4'b1???: n += 1; 4'b01??: n += 2; default: n += 3;", " endcase")},
		{"caseInside", loop("case (a) inside ", "0: n += 1; [1:3]: n += 2; 4, 8: n += 3; default: n += 5;", " endcase")},
		{"caseInsideSum", loop("case (a + 4'd1) inside ", "0: n += 1; [1:3]: n += 2; 4, 8: n += 3; default: n += 5;", " endcase")},
		{"inside", loop("if (a inside {0, [2:3], 9}) n += 1;", "", "")},
		{"insideSum", loop("if ((a + 4'd1) inside {0, [2:3], 9}) n += 1;", "", "")},
		{"long", "module m; function automatic int f(int x); int r; case (x) " + long.String() + " endcase return r; endfunction localparam int V = f(4999), W = f(1); endmodule"},
		{"longGenerate", "module m #(parameter P = 4999); case (P) " + strings.ReplaceAll(long.String(), "r = ", "localparam int K = ") + " endcase endmodule"},
	} {
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				mustElab(b, c.src, Options{})
			}
		})
	}
}
