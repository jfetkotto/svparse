// lrm: 5.7.2 6.12.1
// expect: pass
// A real converts to an integer by rounding to the nearest, away from zero.
module m;
  localparam int A = 1.5, B = 2.5, C = -1.5, D = 1.4, E = 0.5;
  if (A != 2) $error("1.5");
  if (B != 3) $error("2.5");
  if (C != -2) $error("-1.5");
  if (D != 1) $error("1.4");
  if (E != 1) $error("0.5");
endmodule
