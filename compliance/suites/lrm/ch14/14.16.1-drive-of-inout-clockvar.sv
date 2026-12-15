// lrm: 14.16.1 14.16
// expect: pass
// A synchronous drive of an inout clockvar does not change its input side:
// reading it still gives the last sampled value.
module m (input logic clk);
  wire b;
  clocking cb @(posedge clk);
    inout b;
  endclocking
  initial begin
    @(cb);
    cb.b <= 1;
    if (cb.b !== b) ;
  end
endmodule
