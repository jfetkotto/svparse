// lrm: 22.14.2
// expect: pass
// In the 1364-1995 set, "logic" is an ordinary identifier.
`begin_keywords "1364-1995"
module m;
  reg logic;
  wire bit;
  integer class;
endmodule
`end_keywords
