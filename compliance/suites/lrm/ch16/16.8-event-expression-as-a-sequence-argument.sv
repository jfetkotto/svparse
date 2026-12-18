// lrm: 16.8.1
// expect: pass
// A sequence actual argument may be an event_expression: terms joined by "or" or
// ",", in parentheses, and the first need not be an edge.
sequence s (ev);
  @(ev) 1;
endsequence

module m (input clk, a, b);
  cover property (s(posedge clk));
  cover property (s(((a iff b) or negedge clk)));
  cover property (s((posedge clk iff a or edge clk, a iff b, negedge clk)));
endmodule
