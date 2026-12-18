// lrm: 16.10
// expect: pass
// A local variable that is unassigned on a path is a run time matter, and tools
// may warn.
module m (input logic clk, a);
  sequence s; logic v; a ##1 (v == 1'b1); endsequence
endmodule
