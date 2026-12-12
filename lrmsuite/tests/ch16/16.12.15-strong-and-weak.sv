// lrm: 16.12.15 16.12
// expect: pass
// strong(s) requires the sequence to match; weak(s) only that it not fail.
module m (input logic clk, a, b, c);
  assert property (@(posedge clk) strong(a ##1 b) and weak(b ##[1:$] c));
endmodule
