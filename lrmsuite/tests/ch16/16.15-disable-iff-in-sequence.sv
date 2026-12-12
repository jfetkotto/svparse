// lrm: 16.15
// expect: error
// kind: syntax
// error-line: 6
module m (input logic clk, rst, a);
  sequence s; disable iff (rst) a; endsequence
endmodule
