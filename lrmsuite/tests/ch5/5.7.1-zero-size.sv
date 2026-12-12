// lrm: 5.7.1
// expect: error
// kind: semantic
// error-line: 7
// The size of a sized literal is a non-zero unsigned decimal number.
module m;
  logic a = 0'b1;
endmodule
