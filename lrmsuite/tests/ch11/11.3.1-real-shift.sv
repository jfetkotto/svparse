// lrm: 11.3.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  real a, r;
  initial r = a << 1;
endmodule
