// lrm: 16.12.12 16.12
// expect: pass
// p until q holds while p holds up to the tick where q does.
module m (input logic clk, a, b, c);
  assert property (@(posedge clk) a until b);
endmodule
