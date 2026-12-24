// lrm: 5.7.1 22.5.1
// expect: pass
// The size, the base and the digits are three tokens, and a macro may give any
// of them, so a number is not split where its digits come from one.
`define SIZE 8
`define DIGITS 1f
module top;
  if (8'd`SIZE != 8) $error("decimal digits");
  if (8'h`DIGITS != 31) $error("hexadecimal digits");
  if (`SIZE'h1f != 31) $error("size");
endmodule
