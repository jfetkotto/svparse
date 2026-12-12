// lrm: 7.9.3
// expect: error
// kind: semantic
// error-line: 8
module m;
  int a [int];
  int n;
  initial n = a.exists();
endmodule
