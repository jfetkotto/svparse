// lrm: 6.20.1 23.10
// expect: error
// kind: semantic
// error-line: 12 13
// Every instantiation of a design element with no default for a parameter
// shall override it, so each instantiation that does not is an error, also
// when the instances are alike.
module lib #(parameter int W);
  logic [W-1:0] x;
endmodule
module top;
  lib u1 ();
  lib u2 ();
endmodule
