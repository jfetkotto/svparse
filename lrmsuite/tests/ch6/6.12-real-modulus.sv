// lrm: 6.12 11.3.1
// expect: error
// kind: semantic
module m;
  real a = 5.0, b = 2.0, c;
  initial c = a % b;
endmodule
