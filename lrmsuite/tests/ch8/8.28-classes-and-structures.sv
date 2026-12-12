// lrm: 8.28
// expect: pass
module m;
  typedef struct { int a; } s_t;
  class C; s_t s; endclass
  C c;
  initial begin c = new; c.s.a = 1; end
endmodule
