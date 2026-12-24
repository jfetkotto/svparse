// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 10
// "The text specified for macro text shall not be split across" an identifier,
// a keyword or a number.
`define M _v
module top;
  int foo_v = 1;
  initial foo`M = 2;
endmodule
