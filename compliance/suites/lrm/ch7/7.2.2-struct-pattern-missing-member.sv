// lrm: 7.2.2 10.9.2
// expect: error
// kind: semantic
// error-line: 9
// Without default, every member needs a value.
module m;
  typedef struct { int a; int b; } s_t;
  s_t x;
  initial x = '{a: 1};
endmodule
