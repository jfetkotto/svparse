// lrm: 9.2.2.4 10.4.2
// expect: pass
module m;
  logic clk, d, q, r, s;
  always_ff @(posedge clk) q <= #1 d;
  always_comb r <= #1 d;
  always_latch if (clk) s <= #1 d;
endmodule
