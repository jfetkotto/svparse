// lrm: 9.2.2.4
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic clk, d, q;
  always_ff @(posedge clk) begin #1 q <= d; end
endmodule
