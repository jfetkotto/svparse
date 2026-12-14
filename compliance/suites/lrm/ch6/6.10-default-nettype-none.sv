// lrm: 6.10 22.8
// expect: error
// kind: semantic
// error-line: 8
`default_nettype none
module m;
  logic a;
  assign w = a;
endmodule
`default_nettype wire
