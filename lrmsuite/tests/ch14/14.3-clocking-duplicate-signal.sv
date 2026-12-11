// lrm: 14.3
// expect: error
// kind: semantic
module m (input logic clk);
  logic a;
  clocking cb @(posedge clk); input a; output a; endclocking
endmodule
