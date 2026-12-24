// lrm: 5.7.1
// expect: pass
// The size, the base and the digits are three tokens, and a macro may give any
// of them.
`define BASE 'h
module top;
  if (8 `BASE 1f != 31) $error("base");
endmodule
