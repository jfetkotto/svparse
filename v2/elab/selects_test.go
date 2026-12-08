package elab

import "testing"

// Whether a member exists, or a part-select runs the right way, depends on the
// types parameters give, so both are judged in each instance.
func TestSelectsCheckedPerInstance(t *testing.T) {
	for _, c := range []struct {
		src    string
		errors int
	}{
		{"module m; logic x, y; assign y = x.foo; endmodule", 1},
		{"module m #(parameter type T = logic) (output T o); assign o.ready = 1'b1; endmodule", 1},
		{"module m #(parameter type T = logic) (output T o); assign o.ready = 1'b1; endmodule\nmodule top; typedef struct packed { logic ready; } s; s x; m #(.T(s)) u (x); endmodule", 0},
		{"module m; logic [7:0] v; logic [3:0] w; assign w = v[0:3]; endmodule", 1},
		{"module m; logic [0:7] v; logic [3:0] w; assign w = v[3:0]; endmodule", 1},
		{"module m; logic [0:7] v; logic [3:0] w; assign w = v[0:3]; endmodule", 0},
		{"module m; int q [$] = '{1, 2}; int r [$]; initial r = q[1:0]; endmodule", 0},
		{"module m; logic [7:0] v; logic [1:0] w; initial begin : b logic [0:7] v; w = v[0:1]; end endmodule", 0},
	} {
		if _, ds := elaborate(t, c.src, Options{CheckAssignments: true}); len(ds) != c.errors {
			t.Errorf("%q: want %d errors, got %v", c.src, c.errors, ds)
		}
	}
}
