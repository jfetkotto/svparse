// lrm: A.4.1.3
// expect: pass
// A program instance is written like a module instance.
program prg (input logic clk); endprogram
module top;
  logic clk;
  prg p1 (clk);
  prg p2 (.clk);
endmodule
