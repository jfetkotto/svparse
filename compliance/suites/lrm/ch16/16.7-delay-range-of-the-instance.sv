// lrm: 16.7
// expect: pass
module s #(parameter int N = 0) (input logic clk, a, b);
  assert property (@(posedge clk) a |-> ##[1:N] b [*2:N+1]);
endmodule
module m;
  logic clk, a, b;
  s #(3) u (clk, a, b);
endmodule
