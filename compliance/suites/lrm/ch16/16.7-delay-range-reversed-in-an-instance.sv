// lrm: 16.7
// expect: error
// kind: semantic
// error-line: 6
module s #(parameter int N = 3) (input logic clk, a, b);
  assert property (@(posedge clk) a |-> ##[2:N] b);
endmodule
module m;
  logic clk, a, b;
  s u (clk, a, b);
  s #(1) v (clk, a, b);
endmodule
