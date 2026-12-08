package elab

import (
	"strings"
	"testing"
)

// Whole unpacked arrays and structs compare element by element, and a pattern
// takes the type of what it is compared with (LRM 7.4.3, 11.2.2).
func TestAggregateEquality(t *testing.T) {
	d := mustElab(t, `
typedef struct { int a; logic [3:0] b; } s_t;
module top;
  localparam int A [3] = '{6, 4, 2};
  localparam int N [2][2] = '{'{1, 2}, '{3, 4}};
  localparam s_t S = '{a: 1, b: 4'h3};
  localparam s_t L [2] = '{'{a: 1, b: 4'h3}, '{a: 2, b: 4'h4}};
  localparam bit [1:0][2:0] P = '{3'b101, 3'b001};
  localparam logic X [2] = '{1'b1, 1'bx};
  localparam bit T0 = A == '{6, 4, 2};
  localparam bit T1 = '{6, 4, 3} != A;
  localparam bit T2 = N === '{'{1, 2}, '{3, 4}};
  localparam bit T3 = S == '{a: 1, b: 4'h3};
  localparam bit T4 = L !== '{'{a: 1, b: 4'h3}, '{a: 2, b: 4'h5}};
  localparam bit T5 = P == '{3'b101, 3'b001};
  localparam bit T6 = X === '{1'b1, 1'bx};
  localparam logic U = X == '{1'b1, 1'b1};
  localparam logic Z = X == '{1'b0, 1'b1};
  localparam bit F0 = A == '{6, 4, 3};
  localparam bit F1 = A !== A;
  localparam bit F2 = X !== X;
endmodule`, Options{Tops: []string{"top"}})
	n := d.Find("top")
	for _, name := range []string{"T0", "T1", "T2", "T3", "T4", "T5", "T6"} {
		if got := paramStr(n, name); got != "1'b1" {
			t.Errorf("%s = %s, want 1", name, got)
		}
	}
	for _, name := range []string{"F0", "F1", "F2", "Z"} {
		if got := paramStr(n, name); got != "1'b0" {
			t.Errorf("%s = %s, want 0", name, got)
		}
	}
	if got := paramStr(n, "U"); !strings.HasSuffix(got, "x") {
		t.Errorf("U = %s, want x", got)
	}
}

func TestAggregateComparedWithScalar(t *testing.T) {
	_, ds := elaborate(t, `
module top;
  localparam int A [3] = '{6, 4, 2};
  localparam bit B = A == int'(3);
endmodule`, Options{Tops: []string{"top"}})
	if len(ds) == 0 || !strings.Contains(ds[0].Message, "cannot compare") {
		t.Errorf("%v", ds)
	}
}
