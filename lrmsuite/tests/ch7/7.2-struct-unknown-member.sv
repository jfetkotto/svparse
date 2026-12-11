// lrm: 7.2
// expect: error
// kind: semantic
module m;
  struct { int a; } s;
  int x;
  initial x = s.b;
endmodule
