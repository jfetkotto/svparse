// lrm: 12.7.4
// expect: error
// kind: syntax
// error-line: 7 8
module m;
  int n;
  initial do n++;
endmodule
