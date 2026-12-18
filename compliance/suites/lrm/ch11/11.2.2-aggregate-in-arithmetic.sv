// lrm: 11.2.2
// expect: error
// kind: semantic
// error-line: 8
module m;
  typedef struct { int a; } s_t;
  s_t x, y, z;
  initial z = x + y;
endmodule
