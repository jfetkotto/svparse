// lrm: 16.9.2.1
// expect: pass
module m;
  logic clk, a, b, c;
  sequence s1; a [*0:2] ##1 b; endsequence
  sequence s2; (a [*0]) ##1 b; endsequence
  c1: cover property (@(posedge clk) s1);
  c2: cover property (@(posedge clk) s2);
endmodule
