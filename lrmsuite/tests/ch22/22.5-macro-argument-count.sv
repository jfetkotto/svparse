// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 7
`define F(a, b) (a + b)
module m;
  int n = `F(1);
endmodule
