// lrm: 16.12.5 16.12
// expect: pass
// p and q holds when both hold.
module m (input logic clk, a, b, c);
  assert property (@(posedge clk) (a ##1 b) and (b ##1 c));
endmodule
