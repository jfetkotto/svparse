// lrm: 22.14.1 22.14
// expect: pass
// Under the 1364-2001 keywords, logic is an identifier.
`begin_keywords "1364-2001"
module m2;
  reg [63:0] logic;
endmodule
`end_keywords
