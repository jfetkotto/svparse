// lrm: 6.12 11.5.1
// expect: error
// kind: semantic
// error-line: 9
// A real is not a bit vector.
module m;
  real r = 1.0;
  logic b;
  initial b = r[0];
endmodule
