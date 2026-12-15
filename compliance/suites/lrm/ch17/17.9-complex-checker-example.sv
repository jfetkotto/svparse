// lrm: 17.9
// expect: pass
checker c (logic clk, logic a, logic b);
  default clocking @(posedge clk); endclocking
  bit seen;
  always_ff @(posedge clk) if (a) seen <= 1'b1;
  a1: assert property (b |-> seen);
endchecker
module m;
  logic clk, a, b;
  c u (clk, a, b);
endmodule
