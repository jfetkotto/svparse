// lrm: 5.6.1 7.2
// expect: error
// kind: semantic
// error-line: 6
module m;
  typedef struct { int \a ; int a; } s_t;
  s_t s;
endmodule
