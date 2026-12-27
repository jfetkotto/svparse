// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 10
// The values are unique, and that of B is the x of A.
module top;
  typedef enum logic [1:0] {
    A = 'x,
    Z = 'z,
    B = A,
    C = 1
  } t;
  t v;
  initial v = B;
endmodule
