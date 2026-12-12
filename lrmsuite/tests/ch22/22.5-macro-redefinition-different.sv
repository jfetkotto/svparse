// lrm: 22.5.1
// expect: pass
// Redefining a macro is allowed (tools may warn).
`define A 1
`define A 2
module m;
  if (`A != 2) $error("redefinition");
endmodule
