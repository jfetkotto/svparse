// lrm: 16.9.3
// expect: pass
module m (input logic clk, a);
  logic r;
  always @(posedge clk) r = $rose(a);
endmodule
