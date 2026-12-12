// lrm: 16.9.3 16.9.4
// expect: pass
module m (input logic clk, a, b);
  logic [3:0] v;
  assert property (@(posedge clk) $rose(a) |-> $fell(b));
  assert property (@(posedge clk) $stable(v) || $changed(v));
  assert property (@(posedge clk) $past(a) == a);
  assert property (@(posedge clk) $past(v, 2) == v);
  assert property (@(posedge clk) $past(v, 2, a) == v);
  assert property (@(posedge clk) $past(v, , a) == v);
  assert property (@(posedge clk) $sampled(a));
  assert property (@(posedge clk) $rose(a, @(posedge clk)));
  assert property (@(posedge clk) $past(a, 1, , @(posedge clk)) == a);
endmodule
