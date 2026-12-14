// lrm: 14.16
// expect: error
// kind: semantic
// error-line: 8
module m (input logic clk);
  logic a;
  clocking cb @(posedge clk); input a; endclocking
  initial cb.a <= 1;
endmodule
