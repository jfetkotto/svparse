// lrm: 7.9.9
// expect: error
// kind: semantic
// error-line: 8
module m;
  int a [string];
  int b [int];
  initial a = b;
endmodule
