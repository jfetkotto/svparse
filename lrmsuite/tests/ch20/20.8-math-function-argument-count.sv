// lrm: 20.8
// expect: error
// kind: semantic
// error-line: 7
module m;
  real r;
  initial r = $pow(2.0);
endmodule
