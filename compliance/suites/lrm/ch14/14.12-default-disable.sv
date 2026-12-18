// lrm: 14.12
// expect: pass
module m (input logic clk, rst);
  default disable iff rst;
endmodule
