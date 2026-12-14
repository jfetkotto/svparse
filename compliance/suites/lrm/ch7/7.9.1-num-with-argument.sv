// lrm: 7.9.1
// expect: error
// kind: semantic
// error-line: 8
module m;
  int a [int];
  int n;
  initial n = a.num(1);
endmodule
