// lrm: 7.4.5
// expect: error
// kind: semantic
module m;
  int a [4];
  int x;
  initial x = a[1][2][3];
endmodule
