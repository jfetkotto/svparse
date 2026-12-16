// lrm: 6.7
// expect: error
// kind: syntax
// error-line: 7
// The delay follows the whole data type, packed dimensions included.
module m;
  wire logic #3 [1:0] d;
endmodule
