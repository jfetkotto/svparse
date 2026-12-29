// lrm: 9.2.2.4 9.2.2.2 26.2
// expect: error
// kind: semantic
// error-line: 12
// The package has one v for the whole design, and the always_ff of both instances
// assigns it.
package p;
  logic v;
endpackage
module m #(int N = 0) (input logic clk, d);
  import p::*;
  always_ff @(posedge clk) if (N < 5) v <= d;
endmodule
module top(input logic clk, d);
  m #(0) a (clk, d);
  m #(1) b (clk, d);
endmodule
