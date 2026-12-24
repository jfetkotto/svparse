// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 11
// "The text specified for macro text shall not be split across" an identifier,
// a keyword or a number.
`define F foo
`define M _v
module top;
  int foo_v = 1;
  initial `F`M = 2;
endmodule
