// lrm: 14.16
// expect: error
// kind: semantic
module m (input logic clk);
  logic a, b;
  clocking cb @(posedge clk); output a; endclocking
  assign cb.a = b;
endmodule
