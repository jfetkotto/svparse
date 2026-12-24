// lrm: 22.5.1
// expect: pass
// The text of a macro usage is joined across a `` whatever token it makes.
`define EQ =
`define NAME bits
`define N 5
`define OP(a, b) a``b
`define SYS(x) $``x
`define HEX(d) 8'h``d
module top;
  int n;
  initial n `OP(<, `EQ) 3;
  initial n `OP(<<, `EQ) 3;
  if (!(3 `OP(<, `EQ) 3)) $error("an operator");
  if (`SYS(`NAME)(int) != 32) $error("a system function");
  if (`HEX(`N) != 8'h5) $error("the digits of a based number");
endmodule
