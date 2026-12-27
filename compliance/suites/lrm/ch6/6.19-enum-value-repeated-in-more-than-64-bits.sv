// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 9
// The two values are the same in all the bits of the base type.
module top;
  typedef enum bit [127:0] {
    A = 128'h1_0000_0000_0000_0000_0000,
    B = 128'h1_0000_0000_0000_0000_0000
  } t;
  t v;
  initial v = B;
endmodule
