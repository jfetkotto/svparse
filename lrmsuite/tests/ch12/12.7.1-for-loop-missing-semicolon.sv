// lrm: 12.7.1
// expect: error
// kind: syntax
// error-line: 7
module m;
  int i;
  initial for (i = 0; i < 3) ;
endmodule
