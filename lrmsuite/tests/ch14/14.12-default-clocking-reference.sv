// lrm: 14.12
// expect: pass
module m (input logic clk);
  logic a;
  clocking cb @(posedge clk); input a; endclocking
  default clocking cb;
endmodule
