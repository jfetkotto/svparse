// lrm: 14.3
// expect: error
// kind: semantic
module m (input logic clk);
  clocking cb @(posedge clk); endclocking : other
endmodule
