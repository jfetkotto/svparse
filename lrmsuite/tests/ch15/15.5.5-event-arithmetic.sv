// lrm: 15.5.5
// expect: error
// kind: semantic
// error-line: 8
module m;
  event a, b;
  int r;
  initial r = a + b;
endmodule
