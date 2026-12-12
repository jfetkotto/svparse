// lrm: 22.5.1
// expect: pass
`define A 1
`define B `A + `A
`define C(x) x + `B
module m;
  if (`C(1) != 3) $error("nested expansion");
endmodule
