// lrm: 10.9.2
// expect: pass
// A member key takes precedence over a type key, which takes precedence over default.
module m;
  typedef struct { int a; byte b; int c; } s_t;
  localparam s_t S = '{a: 1, int: 2, default: 3};
  if (S.a != 1 || S.b != 3 || S.c != 2) $error("precedence %0d %0d %0d", S.a, S.b, S.c);
endmodule
