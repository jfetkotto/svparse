// lrm: 14.4
// expect: error
// kind: semantic
module m (input logic clk);
  logic a;
  clocking cb @(posedge clk); input #(-1) a; endclocking
endmodule
