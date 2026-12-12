// lrm: 16.8.2 16.8
// expect: pass
// A local variable formal argument starts with the actual's value and can be
// assigned within the sequence.
module m (input logic clk, a, b, c);
  sequence s(local input logic v);
    (1, v = b) ##1 (c == v);
  endsequence
  assert property (@(posedge clk) a |-> s(a));
endmodule
