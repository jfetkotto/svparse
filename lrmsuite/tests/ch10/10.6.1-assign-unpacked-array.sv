// lrm: 10.6.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  int a [4], b [4];
  initial assign a = b;
endmodule
