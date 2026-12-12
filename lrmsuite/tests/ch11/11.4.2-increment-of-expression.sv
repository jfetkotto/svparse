// lrm: 11.4.2
// expect: error
// kind: syntax
// error-line: 7
module m;
  int a, b;
  initial (a + b)++;
endmodule
