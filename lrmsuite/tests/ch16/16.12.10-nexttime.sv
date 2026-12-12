// lrm: 16.12.10 16.12
// expect: pass
// nexttime p holds when p holds one clock tick later.
module m (input logic clk, a, b, c);
  assert property (@(posedge clk) nexttime [2] a);
endmodule
