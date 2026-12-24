// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 10
// "The text specified for macro text shall not be split across" an identifier,
// a keyword or a number.
`define ID(x) x
module top;
  int a;
  init`ID(ial) a = 1;
endmodule
