// lrm: 12.6.1
// expect: error
// kind: semantic
// error-line: 8
module m;
  typedef struct { int a; int b; } s_t;
  s_t s; int r;
  initial if (s matches '{.p}) r = 1;
endmodule
