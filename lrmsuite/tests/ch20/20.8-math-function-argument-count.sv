// lrm: 20.8
// expect: error
// kind: semantic
module m;
  real r;
  initial r = $pow(2.0);
endmodule
