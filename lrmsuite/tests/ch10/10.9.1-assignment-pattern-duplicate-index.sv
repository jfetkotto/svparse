// lrm: 10.9.1
// expect: error
// kind: semantic
// error-line: 6
module m;
  int a [3] = '{0: 1, 0: 2, default: 0};
endmodule
