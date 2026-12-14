// lrm: 7.4.5
// expect: error
// kind: semantic
// error-line: 7
module m;
  real r;
  initial r = r[0];
endmodule
