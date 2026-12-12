// lint-top: top
package p;
  parameter int USED = 1, NOBODY = 2;  // want
  localparam int LNOBODY = 3;          // want
endpackage
module top;
  import p::*;
  localparam int K = USED;
endmodule

// A module instantiated only inside one nothing instantiates is not looked
// into, so what it reads is not used; the outer module's own reads are.
package q;
  parameter int DEEP = 1;              // want
  parameter int SHALLOW = 2;
endpackage
module inner; localparam int X = q::DEEP; endmodule
module orphan; localparam int Y = q::SHALLOW; inner u (); endmodule
