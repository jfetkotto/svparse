// lrm: 16.9.5
// expect: pass
module m;
  logic clk, a, b, c, d;
  sequence s; (a ##1 b) and (c ##2 d); endsequence
  c1: cover property (@(posedge clk) s);
endmodule
