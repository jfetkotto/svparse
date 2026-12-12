// lrm: 6.11 6.11.1
// expect: error
// kind: syntax
// error-line: 7
// Only bit, logic and reg take a packed dimension.
module m;
  int [7:0] x;
endmodule
