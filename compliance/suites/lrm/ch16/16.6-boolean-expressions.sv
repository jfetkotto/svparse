// lrm: 16.6
// expect: pass
module m;
  logic clk, a, b;
  logic [3:0] v;
  a1: assert property (@(posedge clk) (a && !b) || (v == 4'd3 && ^v));
endmodule
