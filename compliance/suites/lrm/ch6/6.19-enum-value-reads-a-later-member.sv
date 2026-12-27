// lrm: 6.19 6.5
// expect: error
// kind: semantic
// error-line: 8
// Y1 is not declared yet. That is the only error: Y0 has no value to repeat.
module top;
  typedef enum {
    Y0 = Y1,
    Y1 = 3
  } t;
  t v;
  initial v = Y1;
endmodule
