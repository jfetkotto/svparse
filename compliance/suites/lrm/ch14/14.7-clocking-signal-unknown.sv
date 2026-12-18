// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 9
module m (input logic clk);
  logic a;
  clocking cb @(posedge clk); input a; endclocking
  int n;
  initial n = cb.nosuch;
endmodule
