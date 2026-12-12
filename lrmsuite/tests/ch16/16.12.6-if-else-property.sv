// lrm: 16.12.6 16.12
// expect: pass
// if (cond) p else q chooses a property by a boolean.
module m (input logic clk, a, b, c);
  assert property (@(posedge clk) if (a) b else c);
endmodule
