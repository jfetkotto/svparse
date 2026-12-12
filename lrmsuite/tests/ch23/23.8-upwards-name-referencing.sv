// lrm: 23.8
// expect: pass
module sub; initial top.x = 1; endmodule
module top;
  int x;
  sub u ();
endmodule
