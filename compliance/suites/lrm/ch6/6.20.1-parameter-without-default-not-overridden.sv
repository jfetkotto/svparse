// lrm: 6.20.1 23.10
// expect: error
// kind: semantic
// error-line: 11
// Every instantiation of a design element with no default for a parameter
// shall override it.
module lib #(parameter int W);
  logic [W-1:0] x;
endmodule
module top;
  lib u ();
endmodule
