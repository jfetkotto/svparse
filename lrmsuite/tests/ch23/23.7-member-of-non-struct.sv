// lrm: 23.7
// expect: error
// kind: semantic
module top;
  int a;
  int n;
  initial n = a.x;
endmodule
