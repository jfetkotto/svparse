// lrm: 17.3
// expect: pass
checker c (logic a, b, event clk = $inferred_clock);
  assert property (@clk a |-> b);
endchecker
module m (input logic clk, a, b);
  c u1 (a, b, posedge clk);
  c u2 (.a(a), .b(b), .clk(posedge clk));
  c u3 (a, b);
  c u4 (.*);
  always @(posedge clk) begin
    c u5 (a, b);
  end
  default clocking cb @(posedge clk); endclocking
  c u6 (a, b);
endmodule
