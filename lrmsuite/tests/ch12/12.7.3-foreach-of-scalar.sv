// lrm: 12.7.3
// expect: error
// kind: semantic
module m;
  int a;
  initial foreach (a[i]) ;
endmodule
