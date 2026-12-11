// lrm: 11.4.11
// expect: error
// kind: semantic
module m;
  typedef struct { int a; } s_t;
  s_t s;
  int i;
  int r;
  initial r = 1 ? s : i;
endmodule
