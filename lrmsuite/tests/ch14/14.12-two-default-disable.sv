// lrm: 14.12
// expect: error
// kind: semantic
// error-line: 7
module m (input logic clk, rst);
  default disable iff rst;
  default disable iff !rst;
endmodule
