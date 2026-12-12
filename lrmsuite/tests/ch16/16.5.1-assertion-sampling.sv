// lrm: 16.5.1
// expect: pass
module m;
  logic clk, a, b;
  a1: assert property (@(posedge clk) a |-> $past(b));
endmodule
