// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 11
// An actual argument may use the macro it is passed to, but G's text leads back
// to G through the argument.
`define F(a) a``_x
`define G `F(`G)
module top;
  int n;
  initial n = `G;
endmodule
