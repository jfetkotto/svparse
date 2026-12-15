// lrm: 16.13.7
// expect: pass
module m;
  logic clk, a, b;
  sequence s;
    int x = 3;
    (a, x = x + 1) ##1 (b && x > 3);
  endsequence
  c1: cover property (@(posedge clk) s);
endmodule
