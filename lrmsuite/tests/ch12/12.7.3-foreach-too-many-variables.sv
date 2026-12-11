// lrm: 12.7.3
// expect: error
// kind: semantic
module m;
  int a [4];
  initial foreach (a[i, j]) ;
endmodule
