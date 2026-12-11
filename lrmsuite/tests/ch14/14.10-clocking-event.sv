// lrm: 14.10
// expect: pass
module m (input logic clk);
  logic a;
  clocking cb @(posedge clk); input a; endclocking
  initial begin
    @(cb);
    @(cb.a);
    wait (cb.a);
    @(posedge cb.a);
  end
endmodule
