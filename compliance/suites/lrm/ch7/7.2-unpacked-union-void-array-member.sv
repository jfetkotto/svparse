// lrm: 7.2
// expect: error
// kind: semantic
// error-line: 8
module m;
  typedef union {
    int a;
    void b [2];
  } u_t;
  u_t u;
  initial u.a = 1;
endmodule
