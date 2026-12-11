// lrm: 14.7
// expect: pass
module m (input logic clk);
  logic a;
  clocking cb @(posedge clk); input a; endclocking
  int n;
  initial begin
    n = cb.a;
    @(cb);
    @(cb.a);
    $display(cb.a);
  end
endmodule
