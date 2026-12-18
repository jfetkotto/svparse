// lrm: 6.11
// expect: pass
// byte, shortint, int, longint and integer are signed; time, bit, logic and
// reg are unsigned; signed and unsigned override the default.
module m;
  localparam byte B = 8'hFF;
  localparam shortint S = 16'hFFFF;
  localparam int I = 32'hFFFF_FFFF;
  localparam longint L = 64'hFFFF_FFFF_FFFF_FFFF;
  localparam integer N = 32'hFFFF_FFFF;
  localparam time T = 64'hFFFF_FFFF_FFFF_FFFF;
  localparam bit [3:0] U = 4'hF;
  localparam bit signed [3:0] V = 4'hF;
  localparam byte unsigned W = 8'hFF;
  localparam int unsigned X = 32'hFFFF_FFFF;
  if (B != -1 || S != -1 || I != -1 || L != -1 || N != -1) $error("signed types");
  if (T < 0 || U < 0) $error("unsigned types");
  if (V != -1) $error("bit signed");
  if (W != 255 || X != 32'hFFFF_FFFF) $error("unsigned override");
endmodule
