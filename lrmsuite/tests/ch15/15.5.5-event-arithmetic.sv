// lrm: 15.5.5
// expect: error
// kind: semantic
module m;
  event a, b;
  int r;
  initial r = a + b;
endmodule
