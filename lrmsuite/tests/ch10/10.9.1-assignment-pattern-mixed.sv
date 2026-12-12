// lrm: 10.9.1
// expect: error
// kind: syntax
// error-line: 6
module m;
  int a [3] = '{0: 1, 2, 3};
endmodule
