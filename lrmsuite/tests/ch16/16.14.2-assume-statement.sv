// lrm: 16.14.2
// expect: pass
module m;
  logic clk, a, b;
  a1: assume property (@(posedge clk) a |-> b);
endmodule
