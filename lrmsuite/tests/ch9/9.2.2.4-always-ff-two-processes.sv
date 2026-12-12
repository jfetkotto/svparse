// lrm: 9.2.2.4
// expect: error
// kind: semantic
// error-line: 8
module m;
  logic clk, d, q;
  always_ff @(posedge clk) q <= d;
  always_ff @(negedge clk) q <= ~d;
endmodule
