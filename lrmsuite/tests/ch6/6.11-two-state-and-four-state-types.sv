// lrm: 6.11 6.11.1
// expect: pass
// byte, shortint, int, longint and bit are 2-state; logic, reg, integer and
// time are 4-state or 2-state as the table says.
module m;
  localparam bit B = 1'bx;
  localparam int I = 32'bx;
  localparam integer N = 32'bx;
  localparam logic L = 1'bx;
  localparam reg R = 1'bz;
  if (B !== 1'b0 || I !== 0) $error("2-state");
  if (N !== 32'bx) $error("integer is 4-state");
  if (L !== 1'bx || R !== 1'bz) $error("4-state");
endmodule
