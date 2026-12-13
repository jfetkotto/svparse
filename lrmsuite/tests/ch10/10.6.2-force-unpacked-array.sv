// lrm: 10.6.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  int a [4], b [4];
  initial force a = b;
endmodule
