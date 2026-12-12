// lrm: 16.9.3
// expect: error
// kind: semantic
// error-line: 7
module m (input logic clk, a);
  int n;
  assert property (@(posedge clk) $past(a, n) == a);
endmodule
