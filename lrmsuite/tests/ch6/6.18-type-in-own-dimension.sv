// lrm: 6.18
// expect: error
// kind: semantic
// error-line: 7
module m;
  typedef struct {
    logic [$bits(s_t)-1:0] mask;
    int value;
  } s_t;
  s_t v;
endmodule
