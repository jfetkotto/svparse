// lrm: 9.2.2.4
// expect: pass
module m;
  logic clk, rst, d, q, r, s;
  always_ff @(posedge clk) q <= d;
  always_ff @(posedge clk or negedge rst) if (!rst) r <= 1'b0; else r <= d;
  always_ff @(clk iff rst) s <= d;
endmodule
