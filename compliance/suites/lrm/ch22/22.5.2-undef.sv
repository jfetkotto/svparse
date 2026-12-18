// lrm: 22.5.2 22.5
// expect: pass
// `undef removes a macro, so `ifdef no longer sees it.
`define W 8
`undef W
module m;
`ifdef W
  initial $error("W is still defined");
`endif
endmodule
