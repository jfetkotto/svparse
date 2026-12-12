// lrm: 16.9.11
// expect: pass
module m;
  logic clk, a, b, c;
  sequence s1; a ##1 b; endsequence
  sequence s2; s1 ##2 c; endsequence
  sequence s3; s2 [*2]; endsequence
  c1: cover property (@(posedge clk) s3);
endmodule
