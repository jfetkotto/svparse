// lrm: 16.8.1
// expect: error
// kind: syntax
// error-line: 9
// An event_expression is a sequence actual argument only: an edge term is no
// operand of a sequence_expr.
module m (input clk, a);
  sequence q;
    a or posedge clk;
  endsequence
endmodule
