// lrm: 22.5.3 22.5
// expect: pass
// `undefineall removes every text macro.
`define A 1
`define B 2
`undefineall
module m;
`ifdef A
  initial $error("A is still defined");
`elsif B
  initial $error("B is still defined");
`endif
endmodule
