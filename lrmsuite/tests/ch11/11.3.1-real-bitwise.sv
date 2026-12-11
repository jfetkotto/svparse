// lrm: 11.3.1
// expect: error
// kind: semantic
module m;
  real a, b, r;
  initial r = a & b;
endmodule
