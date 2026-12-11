// lrm: 14.12
// expect: pass
module m (input logic clk);
  logic a;
  default clocking cb @(posedge clk); input a; endclocking
endmodule
