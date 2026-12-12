// lrm: 10.4 11.3.6
// expect: error
// kind: syntax
// error-line: 7
module m;
  int a, b, c;
  initial a = b = c;
endmodule
