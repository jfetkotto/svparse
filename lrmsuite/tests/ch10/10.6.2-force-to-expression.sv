// lrm: 10.6.2
// expect: error
// kind: syntax
// error-line: 7
module m;
  logic a, b;
  initial force a + b = 1;
endmodule
