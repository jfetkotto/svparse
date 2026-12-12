// lrm: 12.4
// expect: error
// kind: syntax
// error-line: 7
module m;
  int a;
  initial if a = 1;
endmodule
