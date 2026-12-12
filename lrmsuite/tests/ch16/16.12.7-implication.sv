// lrm: 16.12.7 16.12
// expect: pass
// |-> and |=> check the consequent from the end of each antecedent match.
module m (input logic clk, a, b, c);
  assert property (@(posedge clk) (a ##1 b) |=> c);
endmodule
