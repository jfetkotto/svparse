// lrm: 22.14.3 22.14
// expect: pass
// 1364-2001 reserves generate but not uwire.
`begin_keywords "1364-2001"
module m;
  wire uwire;
  genvar i;
  generate for (i = 0; i < 2; i = i + 1) begin : g end endgenerate
endmodule
`end_keywords
