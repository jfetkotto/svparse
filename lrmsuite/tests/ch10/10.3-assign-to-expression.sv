// lrm: 10.3
// expect: error
// kind: syntax
// error-line: 7
module m;
  logic a, b, c;
  assign a + b = c;
endmodule
