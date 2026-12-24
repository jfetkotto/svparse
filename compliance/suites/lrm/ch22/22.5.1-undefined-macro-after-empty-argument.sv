// lrm: 22.5.1 22.5
// expect: error
// kind: syntax
// error-line: 9
// The argument is a macro use, not the name NOPE.
`define JOIN(a, b) a``b
module top;
  int NOPE;
  initial `JOIN(, `NOPE) = 1;
endmodule
