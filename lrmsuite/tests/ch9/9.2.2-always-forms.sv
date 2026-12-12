// lrm: 9.2.2
// expect: pass
module m;
  logic clk, a, b, y, q1, q2, q3;
  always @(posedge clk) q1 <= a;
  always_comb y = a & b;
  always_latch if (clk) q2 <= a;
  always_ff @(posedge clk) q3 <= b;
endmodule
