// lrm: 14.15
// expect: pass
module m;
  logic clk, d;
  clocking cb @(posedge clk); input d; endclocking
  initial begin
    @(cb);
    @(cb.d);
    wait (cb.d);
  end
endmodule
