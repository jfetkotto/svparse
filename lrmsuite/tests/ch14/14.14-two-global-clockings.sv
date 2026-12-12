// lrm: 14.14
// expect: error
// kind: semantic
// error-line: 7
module m (input logic clk);
  global clocking g1 @(posedge clk); endclocking
  global clocking g2 @(negedge clk); endclocking
endmodule
