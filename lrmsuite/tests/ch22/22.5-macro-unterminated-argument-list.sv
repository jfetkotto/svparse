// lrm: 22.5.1
// expect: error
// kind: syntax
`define F(a) (a)
module m;
  int n = `F(1;
endmodule
