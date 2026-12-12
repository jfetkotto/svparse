// lrm: 5.7.1
// expect: error
// kind: syntax
// error-line: 8
// In a decimal literal x and z stand for the whole value and cannot be
// mixed with digits.
module m;
  logic [7:0] a = 8'd1x;
endmodule
