// lrm: 16.13.2
// expect: error
// kind: semantic
// A multiclocked property cannot use the overlapping |-> across clocks.
module m (input logic clk1, clk2, a, b);
  property p; @(posedge clk1) a |-> @(posedge clk2) b; endproperty
endmodule
