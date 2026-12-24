// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 10
// "+" and "*" are two tokens, also written without white space.
`define STAR *
`define OP(a, b) a``b
module top;
  int n;
  initial n = 1 `OP(+, `STAR) 2;
endmodule
