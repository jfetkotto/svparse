package elab

import (
	"slices"
	"testing"
)

// A typedef that names a type of its own name on its right-hand side gets the
// type of that name in an enclosing scope (LRM 26.3, 6.18): a string assigned
// to a variable of it needs a cast, as one assigned to an int does, and its
// width is the int's. The lines are those slang reports.
func TestTypedefOfOuterTypeIsCheckedAsIt(t *testing.T) {
	for name, tc := range map[string]struct {
		src  string
		want []int
	}{
		"class": {`typedef int a_t;
class K; typedef a_t a_t; a_t x; endclass
module top; K k; string s;
  initial begin k = new; k.x = s; end
endmodule`, []int{4}},
		"generate block": {`typedef int a_t;
module top;
  if (1) begin : g typedef a_t a_t; a_t x; localparam int W = $bits(a_t); if (W != 32) $error("W"); end
  string s;
  initial g.x = s;
endmodule`, []int{5}},
		"forward typedef after": {`typedef int a_t;
module top; typedef a_t a_t; typedef a_t; a_t x; string s;
  initial x = s;
endmodule`, []int{3}},
		"class parameter default": {`typedef int a_t;
class K #(type T = a_t); typedef T a_t; a_t x; endclass
module top; K#() k; string s;
  initial begin k = new; k.x = s; end
endmodule`, []int{4}},
		"indirect": {`typedef int a_t;
class K; typedef a_t b_t; typedef b_t a_t; a_t x; endclass
module top; K k; string s;
  initial begin k = new; k.x = s; end
endmodule`, []int{4}},
		"widths": {`typedef int a_t;
module top;
  typedef a_t a_t [$bits(a_t)];
  if ($bits(a_t) != 1024) $error("dimension");
  if (1) begin : g typedef a_t a_t; if ($bits(a_t) != 1024) $error("g"); end
endmodule`, nil},
		"parameter defaults": {`typedef int c_t;
module top #(parameter type P = c_t);
  localparam type T = c_t;
  localparam int W = $bits(c_t);
  typedef byte c_t;
  if ($bits(P) != 32 || $bits(T) != 32 || W != 32 || $bits(c_t) != 8) $error("defaults");
  if (1) begin : g localparam type U = c_t; typedef shortint c_t; if ($bits(U) != 8) $error("g"); end
endmodule`, nil},
	} {
		if got := errorLines(t, tc.src); !slices.Equal(got, tc.want) {
			t.Errorf("%s: errors on lines %v, want %v", name, got, tc.want)
		}
	}
}
