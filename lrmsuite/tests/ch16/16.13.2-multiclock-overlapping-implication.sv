// lrm: 16.13.2
// expect: pass
// The multiclocked overlapping implication waits for the nearest, possibly
// overlapping, tick of the consequent's clock.
module m (input logic clk1, clk2, a, b);
  property p; @(posedge clk1) a |-> @(posedge clk2) b; endproperty
  assert property (p);
endmodule
