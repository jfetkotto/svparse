// lrm: C.2.2 C.2.3
// expect: pass
module m (input logic clk, a, b);
  sequence s; @(posedge clk) a ##1 b; endsequence
  property p; @(posedge clk) s.triggered; endproperty
  assert property (@(posedge clk) $sampled(a));
endmodule
