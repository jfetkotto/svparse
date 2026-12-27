// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 8
// B is 4, so C has the same value.
module top;
  typedef enum {A = 2, B = A * 2,
                C = 4} t;
  t v;
  initial v = C;
endmodule
