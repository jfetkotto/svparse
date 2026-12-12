// lrm: 4.4.2.6
// expect: pass
// Program code and the action blocks of assertions run in the Reactive region.
program p (input logic clk, a);
  initial begin
    @(posedge clk);
    if (a) $display("seen in the reactive region");
  end
endprogram
