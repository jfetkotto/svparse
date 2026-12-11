// lrm: 22.5.1
// expect: pass
`define F(a = 5) (a)
module m;
  if (`F() != 5 || `F(7) != 7) $error("defaults");
endmodule
