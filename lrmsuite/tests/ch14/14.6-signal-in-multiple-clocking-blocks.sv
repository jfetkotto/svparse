// lrm: 14.6
// expect: pass
module m (input logic clk1, clk2);
  logic a, b;
  clocking c1 @(posedge clk1); input a; endclocking
  clocking c2 @(posedge clk2); input a; output b; endclocking
endmodule
