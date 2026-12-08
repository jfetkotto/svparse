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

// Arrays compare if their elements are equivalent and their sizes equal,
// whatever their ranges (LRM 6.22.2, 11.2.2).
func TestAggregateEquivalence(t *testing.T) {
	d := mustElab(t, `
module top;
  localparam int A [0:2] = '{1, 2, 3};
  localparam int B [3:1] = '{1, 2, 3};
  localparam bit signed [31:0] C [3] = '{1, 2, 3};
  localparam bit R = A == B;
  localparam bit E = A === C;
  int x [3], y [0:2];
  initial if (x == y) ;
endmodule`, Options{Tops: []string{"top"}, CheckAssignments: true})
	for _, name := range []string{"R", "E"} {
		if got := paramStr(d.Find("top"), name); got != "1'b1" {
			t.Errorf("%s = %s, want 1", name, got)
		}
	}
}

// Comparing arrays that are not equivalent is an error in procedural code too,
// for the instances where they are not.
func TestProceduralAggregateComparison(t *testing.T) {
	const src = `
module sub #(parameter int N = 3) ();
  int x [N], y [3];
  logic r;
  initial begin
    if (x == y) ;
    r = (x != y);
  end
  assign r = x === y;
endmodule
module top;`
	if _, ds := elaborate(t, src+" sub #(3) a (); endmodule", Options{Tops: []string{"top"}, CheckAssignments: true}); len(ds) != 0 {
		t.Errorf("equal sizes: %v", ds)
	}
	_, ds := elaborate(t, src+" sub #(4) a (); endmodule", Options{Tops: []string{"top"}, CheckAssignments: true})
	n := 0
	for _, d := range ds {
		if strings.Contains(d.Message, "cannot compare") {
			n++
		}
	}
	if n != 3 {
		t.Errorf("want 3 errors: %v", ds)
	}
}
