// lrm: 11.4.13
// expect: error
// kind: syntax
module m;
  int a;
  bit r;
  initial r = a inside {};
endmodule
