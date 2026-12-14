// lrm: 16.12.9
// expect: pass
module m;
  logic clk, a, b, c;
  a1: assert property (@(posedge clk) (a ##1 b) #-# c);
  a2: assert property (@(posedge clk) (a ##1 b) #=# c);
endmodule
