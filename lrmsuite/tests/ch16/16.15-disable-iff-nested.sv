// lrm: 16.15
// expect: error
// kind: semantic
// error-line: 8
// disable iff cannot be nested within a property that already has one.
module m (input logic clk, rst, a, b);
  property p; disable iff (rst) a |-> b; endproperty
  assert property (@(posedge clk) disable iff (rst) p);
endmodule
