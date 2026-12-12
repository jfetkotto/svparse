// lrm: 16.8.1 16.8
// expect: pass
// A sequence formal may be typed; an actual is cast to the formal's type.
module m (input logic clk, a, b, c);
  sequence s(logic x, bit [3:0] n, sequence t);
    x ##1 (n == 4'd2) ##1 t;
  endsequence
  assert property (@(posedge clk) s(a, 4'd2, b ##1 c));
endmodule
