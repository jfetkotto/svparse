// lrm: 16.9.10
// expect: pass
module m;
  logic clk, a, b, c;
  sequence s; (a ##1 b) within (c [*4]); endsequence
  c1: cover property (@(posedge clk) s);
endmodule
