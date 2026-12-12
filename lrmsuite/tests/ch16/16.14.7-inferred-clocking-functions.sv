// lrm: 16.14.7
// expect: pass
module m (input logic clk, rst, a, b);
  default clocking cb @(posedge clk); endclocking
  default disable iff rst;
  assert property (a |-> b);
  assert property (disable iff (1'b0) a);
endmodule
