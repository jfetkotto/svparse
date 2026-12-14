// lrm: 22.6
// expect: error
// kind: syntax
// error-line: 7
`ifdef A
`else
`else
`endif
module m; endmodule
