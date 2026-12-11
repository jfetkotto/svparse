// lrm: 14.12
// expect: error
// kind: semantic
module m (input logic clk, rst);
  default disable iff rst;
  default disable iff !rst;
endmodule
