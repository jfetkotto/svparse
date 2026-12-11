// lrm: 16.13 16.13.1 16.13.2
// expect: pass
module m (input logic clk1, clk2, a, b, c);
  sequence s; @(posedge clk1) a ##1 @(posedge clk2) b; endsequence
  property p1; @(posedge clk1) a |=> @(posedge clk2) b; endproperty
  property p2; @(posedge clk1) a ##1 @(posedge clk2) b ##1 @(posedge clk1) c; endproperty
  property p3; @(posedge clk1) a and @(posedge clk2) b; endproperty
  assert property (p1);
  cover property (s);
endmodule
