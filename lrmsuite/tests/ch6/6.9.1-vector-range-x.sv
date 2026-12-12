// lrm: 6.9.1
// expect: error
// kind: semantic
// error-line: 7
// A range bound must not be x or z.
module m;
  logic [4'bx:0] v;
endmodule
