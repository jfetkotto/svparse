// lrm: 15.5.5.3
// expect: error
// kind: semantic
module m;
  event a, b;
  bit r;
  initial r = a < b;
endmodule
