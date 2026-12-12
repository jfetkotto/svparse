// lrm: 7.9.8
// expect: error
// kind: semantic
// error-line: 8
module m;
  int a [int];
  int n;
  initial n = a.first(5);
endmodule
