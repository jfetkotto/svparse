// lrm: 6.12 11.3.1
// expect: error
// kind: semantic
// error-line: 8
// Bitwise operators do not take reals.
module m;
  real a = 1.0, b = 2.0, c;
  initial c = a & b;
endmodule
