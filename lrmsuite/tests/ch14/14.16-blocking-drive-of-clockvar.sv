// lrm: 14.16
// expect: error
// kind: semantic
// error-line: 9
// A clocking drive is a nonblocking assignment.
module m (input logic clk);
  logic a;
  clocking cb @(posedge clk); output a; endclocking
  initial cb.a = 1;
endmodule
