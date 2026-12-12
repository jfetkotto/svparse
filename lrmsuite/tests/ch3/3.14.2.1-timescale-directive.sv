// lrm: 3.14.2.1
// expect: pass
`timescale 10us / 100ns
module m;
  logic a;
  initial #3 a = 1;
endmodule
