// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 7
`define F(a) (a)
module m;
  int n = `F(1;
endmodule
