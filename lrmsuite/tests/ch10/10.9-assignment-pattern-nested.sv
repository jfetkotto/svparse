// lrm: 10.9.2
// expect: pass
module m;
  typedef struct { int a; struct { int b; int c; } in; int arr [2]; } s_t;
  s_t s = '{a: 1, in: '{b: 2, c: 3}, arr: '{4, 5}};
  s_t t = '{1, '{2, 3}, '{4, 5}};
  s_t u = '{default: 0};
endmodule
