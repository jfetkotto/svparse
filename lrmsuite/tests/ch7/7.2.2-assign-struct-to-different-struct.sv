// lrm: 7.2.2 6.22
// expect: error
// kind: semantic
// error-line: 9
module m;
  typedef struct { int a; } s_t;
  typedef struct { int a; } t_t;
  s_t x; t_t y;
  initial x = y;
endmodule
