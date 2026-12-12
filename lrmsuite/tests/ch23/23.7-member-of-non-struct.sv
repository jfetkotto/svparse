// lrm: 23.7
// expect: error
// kind: semantic
// error-line: 8
module top;
  int a;
  int n;
  initial n = a.x;
endmodule
