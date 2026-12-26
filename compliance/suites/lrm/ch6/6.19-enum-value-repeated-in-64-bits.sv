// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 9
// Both are -1 after the cast to the base type, in which '1 is all ones.
module top;
  typedef enum longint {
    A = '1,
    B = -1
  } t;
  t v;
  initial v = B;
endmodule
