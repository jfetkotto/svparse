// lrm: 14.14
// expect: error
// kind: semantic
module m (input logic clk);
  global clocking g1 @(posedge clk); endclocking
  global clocking g2 @(negedge clk); endclocking
endmodule
