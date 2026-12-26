package driver

import (
	"slices"
	"testing"
)

// The header of a loop generate sees its genvar and what is around the loop,
// not what the block declares, which is a scope of its own (LRM 27.4).
func TestHeaderOfALoopGenerate(t *testing.T) {
	const undeclared = `1: "N" is not declared (23.9)`
	for _, tc := range []struct {
		src  string
		want []string
	}{
		// "BODY" is what each block says once a value in it is right.
		{`module m; localparam int N = 3; for (genvar i = 0; i < N; i++) begin : g localparam int N = 7; if (N == 7) $warning("right"); end if (N != 3) $error("N"); endmodule`, nil},
		{`module m; localparam int N = 1; for (genvar i = N; i < 2; i++) begin : g localparam int N = 7; if (i == 1 && N == 7) $warning("right"); else $error("N"); end endmodule`, nil},
		{`module m; localparam int N = 2; for (genvar i = 0; i < 3; i += N) begin : g int N; if (i != 1) $warning("right"); else $error("N"); end endmodule`, nil},
		{`module m; localparam int N = 3; genvar i; for (i = N; i < N + 1; i += N) begin : g localparam int N = i; if (N == 3) $warning("right"); else $error("N"); end endmodule`, nil},
		{`module m; localparam int N = 3; for (genvar i = 0; i < N; i++) begin : g for (genvar j = 0; j < N; j++) begin : h localparam int N = 7; if (N == 7) $warning("right"); end localparam int M = 1; end endmodule`, nil},
		{`module m; for (genvar i = 0; i < N; i++) begin : g localparam int N = 7; int x = N; end endmodule`, []string{undeclared}},
		{`module m; for (genvar i = N; i < 3; i++) begin : g localparam int N = 0; int x = N; end endmodule`, []string{undeclared}},
		{`module m; for (genvar i = 0; i < 3; i += N) begin : g localparam int N = 1; int x = N; end endmodule`, []string{undeclared}},
	} {
		for _, queryFirst := range []bool{false, true} {
			got, wrong := throughMessages(t, queryFirst, tc.src)
			wrong = slices.DeleteFunc(wrong, func(s string) bool { return s == "1: expression is not constant (11.2.1)" })
			slices.Sort(wrong)
			if wrong = slices.Compact(wrong); !slices.Equal(wrong, tc.want) || len(tc.want) == 0 && len(got) == 0 {
				t.Errorf("queries first %v: %s\nright %q\ngot  %q\nwant %q", queryFirst, tc.src, got, wrong, tc.want)
			}
		}
	}
}
