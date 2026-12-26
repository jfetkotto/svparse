// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 9
// It is an error to increment the maximum value of the enum.
module top;
  typedef enum longint {
    A = 64'h7fff_ffff_ffff_ffff,
    B
  } t;
  t v;
  initial v = B;
endmodule
