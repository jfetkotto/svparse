// lrm: 10.4 11.3.6
// expect: error
// kind: syntax
module m;
  int a, b, c;
  initial a = b = c;
endmodule
