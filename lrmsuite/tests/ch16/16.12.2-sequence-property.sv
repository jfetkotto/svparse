// lrm: 16.12.2 16.12
// expect: pass
// A sequence used as a property holds when the sequence matches.
module m (input logic clk, a, b, c);
  assert property (@(posedge clk) a ##1 b);
endmodule
