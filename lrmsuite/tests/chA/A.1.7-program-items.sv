// lrm: A.1.7
// expect: pass
// A program holds variables, initial and final blocks, and continuous
// assignments, but no always blocks or module instances.
program prog (input logic clk);
  logic x;
  initial ;
  final $display();
  assign x = clk;
endprogram
