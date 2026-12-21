// lrm: 10.9.2 6.18
// expect: pass
module m;
  typedef struct { int c_t; int b; } s_t;
  localparam s_t S = '{c_t: 1, b: 2};
  localparam s_t T = s_t'{c_t: 3, default: 0};
  typedef byte c_t;
  c_t c;
  if (S.c_t != 1 || T.c_t != 3) $error("c_t keys name members");
endmodule
