// lrm: 7.2
// expect: error
// kind: semantic
// error-line: 8
module m;
  typedef struct {
    int a;
    void b [2];
  } s_t;
  s_t s;
  initial s.a = 1;
endmodule
