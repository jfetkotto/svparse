// lrm: 16.9.3
// expect: error
// kind: semantic
// error-line: 6
module s #(parameter int N = 2) (input logic clk, a, b);
  assert property (@(posedge clk) a |-> $past(b, N - 1));
endmodule
module m;
  logic clk, a, b;
  s u (clk, a, b);
  s #(1) v (clk, a, b);
endmodule
