// lrm: 16.5.2
// expect: pass
module m;
  logic clk, a, b;
  default clocking @(posedge clk); endclocking
  a1: assert property (a |=> b);
endmodule
