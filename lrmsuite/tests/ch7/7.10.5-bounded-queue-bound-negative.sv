// lrm: 7.10.5
// expect: error
// kind: semantic
// error-line: 7
// The bound is a positive integer.
module m;
  int q [$:-1];
endmodule
