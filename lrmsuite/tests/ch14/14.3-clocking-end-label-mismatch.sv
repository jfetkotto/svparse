// lrm: 14.3
// expect: error
// kind: semantic
// error-line: 6
module m (input logic clk);
  clocking cb @(posedge clk); endclocking : other
endmodule
