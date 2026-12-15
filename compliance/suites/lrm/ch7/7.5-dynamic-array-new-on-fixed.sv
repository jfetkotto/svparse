// lrm: 7.5.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  int a [4];
  initial a = new[4];
endmodule
