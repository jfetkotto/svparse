package elab

import (
	"strings"
	"testing"
)

// Fixed-size unpacked arrays assign only to arrays with as many elements (LRM
// 7.6).
func TestFixedArraySizeMismatch(t *testing.T) {
	_, ds := elaborate(t, `module top;
  typedef byte three_t [3];
  typedef byte four_t [4];
  localparam three_t A = '{1, 2, 3};
  localparam four_t B = A;
endmodule
`, Options{})
	for _, d := range ds {
		if strings.Contains(d.Message, "cannot assign") {
			return
		}
	}
	t.Fatalf("diagnostics: %v", ds)
}

// The sizes are those of the instance, and the index ranges need not match.
func TestFixedArraySameSize(t *testing.T) {
	mustElab(t, `module child #(parameter int N = 1, parameter int P [N] = '{N{0}}) ();
  localparam int Q [N-1:0] = P;
endmodule
module top;
  localparam int A [3] = '{1, 2, 3};
  localparam int B [7:5] = A;
  child #(.N(3), .P(B)) u ();
endmodule
`, Options{})
}
