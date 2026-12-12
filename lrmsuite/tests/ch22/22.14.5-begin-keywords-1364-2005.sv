// lrm: 22.14.5 22.14
// expect: pass
// 1364-2005 reserves uwire but not the SystemVerilog keywords.
`begin_keywords "1364-2005"
module m;
  uwire u;
  reg logic, bit;
endmodule
`end_keywords
