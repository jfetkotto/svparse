// lrm: 6.19 6.19.2
// expect: error
// kind: semantic
// error-line: 8
// A0 to A2 take 14, 15 and 16, and the base type holds no more than 15.
module top;
  typedef enum bit [3:0] {
    A[3] = 14
  } t;
  t v;
  initial v = A0;
endmodule
