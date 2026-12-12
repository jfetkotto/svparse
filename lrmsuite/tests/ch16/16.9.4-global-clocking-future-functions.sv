// lrm: 16.9.4
// expect: pass
module m (input logic clk, a);
  global clocking g @(posedge clk); endclocking
  assert property (@(posedge clk) $future_gclk(a));
  assert property (@(posedge clk) $rising_gclk(a));
  assert property (@(posedge clk) $falling_gclk(a));
  assert property (@(posedge clk) $steady_gclk(a));
  assert property (@(posedge clk) $changing_gclk(a));
  assert property (@(posedge clk) $past_gclk(a) == a);
  assert property (@(posedge clk) $rose_gclk(a));
  assert property (@(posedge clk) $fell_gclk(a));
  assert property (@(posedge clk) $stable_gclk(a));
  assert property (@(posedge clk) $changed_gclk(a));
endmodule
