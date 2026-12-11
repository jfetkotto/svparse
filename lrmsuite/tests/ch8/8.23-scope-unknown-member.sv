// lrm: 8.23
// expect: error
// kind: semantic
module m;
  class C; static int n; endclass
  int x;
  initial x = C::nosuch;
endmodule
