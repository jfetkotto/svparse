// lrm: 16.12.3 16.12
// expect: pass
// not p holds when p does not.
module m (input logic clk, a, b, c);
  assert property (@(posedge clk) not (a ##1 b));
endmodule
