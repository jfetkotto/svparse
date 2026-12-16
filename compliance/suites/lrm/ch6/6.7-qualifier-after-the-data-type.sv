// lrm: 6.7
// expect: error
// kind: syntax
// error-line: 7
// A vectored or scalared qualifier comes before the data type, not after it.
module m;
  wire logic scalared [1:0] b;
endmodule
