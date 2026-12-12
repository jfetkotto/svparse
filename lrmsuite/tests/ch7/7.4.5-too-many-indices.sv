// lrm: 7.4.5
// expect: error
// kind: semantic
// error-line: 8
module m;
  int a [4];
  int x;
  initial x = a[1][2][3];
endmodule
