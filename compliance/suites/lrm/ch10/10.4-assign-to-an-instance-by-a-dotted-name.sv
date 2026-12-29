// lrm: 10.4
// expect: error
// kind: semantic
// error-line: 10
module t;
  int x;
endmodule
module top;
  t u();
  initial top.u = 1;
endmodule
