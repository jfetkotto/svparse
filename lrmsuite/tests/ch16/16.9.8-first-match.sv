// lrm: 16.9.8
// expect: pass
module m;
  logic clk, a, b;
  sequence s; first_match(a ##[1:3] b); endsequence
  c1: cover property (@(posedge clk) s);
endmodule
