// lrm: 14.16
// expect: error
// kind: semantic
// error-line: 8
module m (input logic clk);
  logic a, b;
  clocking cb @(posedge clk); output a; endclocking
  assign cb.a = b;
endmodule
