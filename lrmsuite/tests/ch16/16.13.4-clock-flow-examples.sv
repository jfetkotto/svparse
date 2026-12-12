// lrm: 16.13.4
// expect: pass
module m;
  logic clk1, clk2, a, b;
  a1: assert property (@(posedge clk1) a |=> @(posedge clk2) b);
endmodule
