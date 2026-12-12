// lrm: 7.4.1
// expect: error
// kind: syntax
// error-line: 7
// int is not a packed array element: it already has a width.
module m;
  int [3:0] a;
endmodule
