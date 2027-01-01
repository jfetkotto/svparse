// lrm: 11.4.11 6.12.1
// expect: pass
module m;
  localparam real R = 1'bx ? 1.0 : 2.0;
  if (R != 0.0) $error("unequal real arms");
  if ((1'bz ? 2 : 1.0) != 0.0) $error("unequal after conversion");
  if ((1'bx ? -2.0 : -2) != -2.0) $error("equal after conversion");
  if ((1'bz ? shortreal'(1.5) : 1.5) != 1.5) $error("equal after widening");
  if ((1'bx ? 4'b10x1 : 9.0) != 9.0) $error("clear only the X bit");
  if ((1'bz ? -7.0 : 4'sb10z1) != -7.0) $error("keep the sign when clearing Z");
endmodule
