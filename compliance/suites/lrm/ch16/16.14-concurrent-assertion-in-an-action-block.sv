// lrm: 16.14.1
// expect: error
// kind: syntax
// error-line: 8
// The action_block shall not include any concurrent assert, assume or cover
// statement.
module m (input clk, a);
  assert property (@(posedge clk) a) assert property (a);
endmodule
