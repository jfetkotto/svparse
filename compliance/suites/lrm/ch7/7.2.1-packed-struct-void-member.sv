// lrm: 7.2.1
// expect: error
// kind: semantic
// error-line: 8
module m;
  typedef struct packed {
    int a;
    void b;
  } s_t;
  s_t s;
endmodule
