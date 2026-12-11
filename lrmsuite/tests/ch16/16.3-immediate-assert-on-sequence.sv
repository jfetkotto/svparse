// lrm: 16.3
// expect: error
// kind: semantic
// An immediate assertion takes an expression, not a sequence.
module m;
  logic a, b;
  initial assert (a ##1 b);
endmodule
