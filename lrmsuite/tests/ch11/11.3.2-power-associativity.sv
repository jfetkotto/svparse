// lrm: 11.3.2 11.4.3
// expect: pass
// ** is left associative: 2**3**2 is (2**3)**2 = 64.
module m;
  localparam int X = 2 ** 3 ** 2;
  if (X != 64) $error("2**3**2 = %0d", X);
endmodule
