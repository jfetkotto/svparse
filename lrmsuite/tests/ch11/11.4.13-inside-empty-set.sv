// lrm: 11.4.13
// expect: error
// kind: syntax
// error-line: 8
module m;
  int a;
  bit r;
  initial r = a inside {};
endmodule
