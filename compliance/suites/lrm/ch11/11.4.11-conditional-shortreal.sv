// lrm: 11.4.11 6.12
// expect: pass
module m;
  localparam shortreal S = 1.0;
  localparam C = 0 ? S : 16777217;
  localparam R = 1 ? 16777217 : S;
  if (C != 16777216.0) $error("incorrect value");
  if ($bits(C) != 32) $error("incorrect type width");
  if (R != 16777216.0) $error("incorrect value with reversed arms");
  if ($bits(1 ? S : 16777217) != 32) $error("selected shortreal");
  if ($bits(0 ? S : S) != 32) $error("two shortreal arms");
  if ($bits(1 ? S : 1.0) != 64) $error("real promotion");
  localparam X = 1'bx ? shortreal'(16777216) : 16777217;
  if (X != 16777216.0) $error("equal after rounding");
  if ((1'bz ? 2 : S) != 0.0) $error("unequal arms");
endmodule
