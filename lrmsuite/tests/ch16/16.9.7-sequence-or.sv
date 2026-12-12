// lrm: 16.9.7
// expect: pass
module m;
  logic clk, a, b, c, d;
  sequence s; (a ##1 b) or (c ##2 d); endsequence
  c1: cover property (@(posedge clk) s);
endmodule
