// lrm: 6.12.1
// expect: pass
// A real becomes an integer by rounding away from zero on a tie; an integer
// becomes a real exactly. $rtoi truncates instead.
module m;
  localparam int A = int'(2.5), B = int'(-2.5), C = int'(2.4), D = int'(2.6);
  localparam real R = 5;
  localparam int T = $rtoi(2.9), U = $rtoi(-2.9);
  if (A != 3 || B != -3 || C != 2 || D != 3) $error("rounding");
  if (R != 5.0) $error("int to real");
  if (T != 2 || U != -2) $error("$rtoi truncates");
  if ($itor(3) != 3.0) $error("$itor");
endmodule
