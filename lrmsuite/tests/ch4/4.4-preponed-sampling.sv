// lrm: 4.4.2.1
// expect: pass
module m (input logic clk, a);
  clocking cb @(posedge clk); input #1step a; endclocking
  assert property (@(posedge clk) $sampled(a) |-> a);
endmodule
