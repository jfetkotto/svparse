// lrm: 12.7.3
// expect: error
// kind: semantic
// error-line: 7
module m;
  int a;
  initial foreach (a[i]) ;
endmodule
