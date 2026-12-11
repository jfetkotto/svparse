// lrm: 7.4.5
// expect: error
// kind: semantic
module m;
  real r;
  initial r = r[0];
endmodule
