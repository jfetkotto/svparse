// lrm: 7.8.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  int a [string];
  initial a[5] = 1;
endmodule
