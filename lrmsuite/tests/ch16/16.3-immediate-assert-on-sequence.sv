// lrm: 16.3
// expect: error
// kind: syntax
// error-line: 8
// An immediate assertion takes an expression, not a sequence.
module m;
  logic a, b;
  initial assert (a ##1 b);
endmodule
