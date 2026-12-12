// lrm: 4.4.2.5
// expect: pass
// Concurrent assertions are evaluated in the Observed region, on values
// sampled in the Preponed region.
module m (input logic clk, a, b);
  assert property (@(posedge clk) a |-> b);
endmodule
