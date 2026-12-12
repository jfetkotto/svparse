// lrm: 14.4
// expect: error
// kind: semantic
// error-line: 7
module m (input logic clk);
  logic a;
  clocking cb @(posedge clk); input #(-1) a; endclocking
endmodule
