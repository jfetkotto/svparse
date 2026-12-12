// lrm: 16.9.3
// expect: error
// kind: semantic
// error-line: 6
module m (input logic clk);
  assert property (@(posedge clk) $rose());
endmodule
