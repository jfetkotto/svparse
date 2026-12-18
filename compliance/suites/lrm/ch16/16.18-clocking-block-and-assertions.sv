// lrm: 16.18
// expect: pass
module m (input logic clk, a, b);
  clocking cb @(posedge clk); input a, b; endclocking
  assert property (@(cb) cb.a |-> cb.b);
  default clocking cb;
  assert property (a |-> b);
endmodule
