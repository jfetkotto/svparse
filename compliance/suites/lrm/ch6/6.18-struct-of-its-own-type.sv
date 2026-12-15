// lrm: 6.18
// expect: error
// kind: semantic
// error-line: 8
module m;
  typedef struct s_t;
  typedef struct {
    s_t next;
    int value;
  } s_t;
  s_t v;
endmodule
