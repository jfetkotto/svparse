// lrm: 16.15
// expect: pass
module m (input logic clk, rst, a, b);
  assert property (@(posedge clk) disable iff (rst) a |-> b);
  property p; disable iff (rst) a |-> b; endproperty
  assert property (@(posedge clk) p);
endmodule
