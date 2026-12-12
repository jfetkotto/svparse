package elab

import (
	"fmt"
	"testing"
)

// A constant function that fills a packed result one bit at a time, as pin
// and connection tables are built.
func BenchmarkConstantBitFill(b *testing.B) {
	for _, n := range []int{64, 128, 256} {
		src := fmt.Sprintf(`module top;
  localparam int N = %d;
  function automatic bit [N-1:0][N-1:0] fill();
    fill = '0;
    for (int i = 0; i < N; i++) for (int j = 0; j < N; j++) fill[i][j] = 1'b1;
  endfunction
  localparam bit [N-1:0][N-1:0] T = fill();
endmodule
`, n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if _, ds := elaborate(b, src, Options{}); len(ds) > 0 {
					b.Fatal(ds)
				}
			}
		})
	}
}
