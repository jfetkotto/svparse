// lrm: 3.4
// expect: pass
// A program block holds testbench code and runs in the reactive region.
program p (input logic clk);
  logic seen;
  initial begin
    @(posedge clk);
    seen = 1;
  end
endprogram
