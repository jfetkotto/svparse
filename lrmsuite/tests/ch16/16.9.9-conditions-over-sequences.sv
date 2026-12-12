// lrm: 16.9.9
// expect: pass
module m;
  logic clk, a, b, c;
  sequence s; a throughout (b ##1 c); endsequence
  c1: cover property (@(posedge clk) s);
endmodule
