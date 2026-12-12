// lrm: 5.7.2
// expect: pass
module m;
  localparam real a = 1.2, b = 0.1, c = 2394.26331, d = 1.2E12, e = 1.30e-2, f = 0.1e-0,
       g = 23E10, h = 29E-2, i = 236.123_763_e-12, j = 1_0.0_1, k = 1E+3;
  if (a != 1.2) $error("a");
  if (1.5e1 != 15.0) $error("exponent");
  if (23E10 != 230000000000.0) $error("g");
  if (2.5E-1 != 0.25) $error("negative exponent");
endmodule
