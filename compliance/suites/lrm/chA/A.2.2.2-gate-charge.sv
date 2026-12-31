// lrm: A.2.2.2
// expect: error
// kind: syntax
// error-line: 6
module m; wire a,b;
  buf (small,strong1) (a,b);
endmodule
