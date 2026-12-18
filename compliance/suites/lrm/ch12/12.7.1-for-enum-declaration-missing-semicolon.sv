// lrm: 12.7.1
// expect: error
// kind: syntax
// error-line: 7
// The initialisation and the condition are separated by a ';'.
module m;
  initial for (enum {A, B} f = A f != B; f = B) begin end
endmodule
