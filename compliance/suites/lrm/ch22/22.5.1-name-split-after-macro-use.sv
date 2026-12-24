// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 10
// "The text specified for macro text shall not be split across" an identifier,
// a keyword or a number.
`define ID(x) x
module top;
  int foo_k = 1;
  initial `ID(foo)_k = 2;
endmodule
