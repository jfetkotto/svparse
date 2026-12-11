// lrm: 10.4 11.4.1
// expect: error
// kind: semantic
module m;
  real r;
  initial r &= 1;
endmodule
