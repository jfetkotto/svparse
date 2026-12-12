// lrm: 14.12
// expect: error
// kind: semantic
// error-line: 7
module m (input logic clk);
  default clocking c1 @(posedge clk); endclocking
  default clocking c2 @(negedge clk); endclocking
endmodule
