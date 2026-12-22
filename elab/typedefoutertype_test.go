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

// Only the order within a scope a reference is written in counts (LRM 26.3).
// A bind's actuals are resolved in its target as if the instance stood at the
// end of it (LRM 23.11), so a bind written above the target sees all the
// target declares; a wildcard import written after a reference supplies
// nothing to it, typedef below or not; and a type parameter or class declared
// below a reference is passed over as a typedef is. The lines are those slang
// reports.
func TestOrderCountsOnlyWhereTheReferenceIsWritten(t *testing.T) {
	for name, tc := range map[string]struct {
		src  string
		want []int
	}{
		"bind above its target": {`typedef shortint a_t;
bind tgt chk #(.W($bits(a_t))) u();
module chk #(int W = 0); if (W != 32) $error("W"); endmodule
module tgt; typedef int a_t; endmodule
module top; tgt t(); endmodule`, nil},
		"bind above its target, in a module": {`typedef shortint a_t;
module binds; bind tgt chk #(.W($bits(a_t))) u(); endmodule
module chk #(int W = 0); if (W != 32) $error("W"); endmodule
module tgt; if (1) begin : g end typedef int a_t; endmodule
module top; tgt t(); endmodule`, nil},
		"bind below its target": {`typedef shortint a_t;
module chk #(int W = 0); if (W != 32) $error("W"); endmodule
module tgt; typedef int a_t; endmodule
bind tgt chk #(.W($bits(a_t))) u();
module top; tgt t(); endmodule`, nil},
		"type after a later wildcard import": {`typedef shortint a_t;
package p; typedef int a_t; endpackage
module top; localparam int W = $bits(a_t); import p::*; if (W != 16) $error("W"); endmodule`, nil},
		"value after a later wildcard import": {`parameter int a_t = 7;
package p; parameter int a_t = 5; endpackage
module top; localparam int W = a_t; import p::*; if (W != 7) $error("W"); endmodule`, nil},
		"later wildcard import in a block": {`package p; parameter int x = 1; endpackage
package q; parameter int x = 2; endpackage
module top; import p::*;
  if (1) begin : b localparam int W = x; import q::*; if (W != 1) $error("W"); end
endmodule`, nil},
		"wildcard import before the reference": {`typedef shortint a_t;
package p; typedef int a_t; endpackage
module top; import p::*; localparam int W = $bits(a_t); if (W != 32) $error("W"); endmodule`, nil},
		"localparam type below": {`typedef int a_t;
module top; localparam int W = $bits(a_t); localparam type a_t = byte;
  if (W != 32 || $bits(a_t) != 8) $error("W");
endmodule`, nil},
		"class below": {`typedef int C;
module top; localparam int W = $bits(C); class C; endclass
  if (W != 32) $error("W");
endmodule`, nil},
	} {
		if got := errorLines(t, tc.src); !slices.Equal(got, tc.want) {
			t.Errorf("%s: errors on lines %v, want %v", name, got, tc.want)
		}
	}
}
