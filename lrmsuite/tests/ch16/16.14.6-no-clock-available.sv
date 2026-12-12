// lrm: 16.14.6 16.16
// expect: error
// kind: semantic
// error-line: 8
// A concurrent assertion outside procedural code needs a clock from itself or
// a default clocking.
module m (input logic a, b);
  assert property (a |-> b);
endmodule
