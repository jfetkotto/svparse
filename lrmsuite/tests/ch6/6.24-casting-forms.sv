// lrm: 6.24
// expect: pass
module m;
  int a = int'(3.7);
  logic [7:0] b = 8'(a);
  shortint s = signed'(b);
  real r = real'(a);
endmodule
