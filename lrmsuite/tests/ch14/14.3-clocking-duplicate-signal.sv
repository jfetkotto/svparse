// lrm: 14.3
// expect: error
// kind: semantic
// error-line: 7
module m (input logic clk);
  logic a;
  clocking cb @(posedge clk); input a; output a; endclocking
endmodule
