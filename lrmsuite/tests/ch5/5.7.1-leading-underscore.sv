// lrm: 5.7.1
// expect: error
// kind: syntax
// error-line: 7
// An underscore cannot be the first character of the digits.
module m;
  logic [3:0] a = 4'b_1010;
endmodule
