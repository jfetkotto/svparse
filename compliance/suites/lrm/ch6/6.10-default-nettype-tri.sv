// lrm: 6.10 22.8
// expect: pass
`default_nettype tri
module m;
  logic a;
  assign w = a;
endmodule
`default_nettype wire
