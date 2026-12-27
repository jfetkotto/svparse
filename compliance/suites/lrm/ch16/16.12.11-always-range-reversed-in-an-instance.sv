// lrm: 16.12.11
// expect: error
// kind: semantic
// error-line: 6
module s #(parameter int N = 3) (input logic clk, a);
  assert property (@(posedge clk) always [2:N] a);
endmodule
module m;
  logic clk, a;
  s u (clk, a);
  s #(1) v (clk, a);
endmodule
