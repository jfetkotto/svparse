// lrm: 7.2.1
// expect: error
// kind: semantic
// error-line: 6
module m;
  typedef union packed { void a; int b; } u_t;
  u_t u;
endmodule
