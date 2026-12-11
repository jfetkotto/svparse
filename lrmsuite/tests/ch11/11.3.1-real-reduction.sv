// lrm: 11.3.1
// expect: error
// kind: semantic
module m;
  real a;
  bit r;
  initial r = &a;
endmodule
