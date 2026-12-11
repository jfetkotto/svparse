// lrm: 11.3.1
// expect: error
// kind: semantic
module m;
  real a, r;
  initial r = a << 1;
endmodule
