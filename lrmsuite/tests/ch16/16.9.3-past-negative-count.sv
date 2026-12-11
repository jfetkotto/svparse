// lrm: 16.9.3
// expect: error
// kind: semantic
module m (input logic clk, a);
  assert property (@(posedge clk) $past(a, -1) == a);
endmodule
