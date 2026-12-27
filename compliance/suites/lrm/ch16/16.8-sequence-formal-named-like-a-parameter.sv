// lrm: 16.8
// expect: pass
module s #(parameter int N = 1) (input logic clk, a, b);
  sequence q(N);
    a ##[2:N] b;
  endsequence
  sequence r(N);
    a ##1 $past(b, N);
  endsequence
  assert property (@(posedge clk) q(3));
  assert property (@(posedge clk) r(3));
endmodule
module m;
  logic clk, a, b;
  s u (clk, a, b);
  s #(0) v (clk, a, b);
endmodule
