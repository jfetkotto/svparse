// lrm: A.2.2.2
// expect: error
// kind: syntax
// error-line: 6
module m(input i);
  wire (strong0, medium) x = i;
endmodule
