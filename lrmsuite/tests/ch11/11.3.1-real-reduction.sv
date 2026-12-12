// lrm: 11.3.1
// expect: error
// kind: semantic
// error-line: 8
module m;
  real a;
  bit r;
  initial r = &a;
endmodule
