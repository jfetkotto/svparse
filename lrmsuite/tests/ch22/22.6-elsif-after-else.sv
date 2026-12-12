// lrm: 22.6
// expect: error
// kind: syntax
// error-line: 7
`ifdef A
`else
`elsif B
`endif
module m; endmodule
