// lrm: 14.5
// expect: error
// kind: semantic
// error-line: 8
// An output clockvar is assigned, so its expression must be an lvalue.
module m (input logic clk);
  logic a, b;
  clocking cb @(posedge clk); output o = a + b; endclocking
endmodule
