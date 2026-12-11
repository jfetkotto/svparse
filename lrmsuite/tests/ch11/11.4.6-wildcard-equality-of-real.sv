// lrm: 11.4.6
// expect: error
// kind: semantic
module m;
  real a;
  bit r;
  initial r = a ==? 1.0;
endmodule
