// lrm: 16.12.4 16.12
// expect: pass
// p or q holds when either holds.
module m (input logic clk, a, b, c);
  assert property (@(posedge clk) (a ##1 b) or (b ##1 c));
endmodule
