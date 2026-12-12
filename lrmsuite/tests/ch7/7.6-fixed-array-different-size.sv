// lrm: 7.6
// expect: error
// kind: semantic
// error-line: 7
module m;
  int a [3], b [4];
  initial a = b;
endmodule
