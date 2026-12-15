// lrm: 6.12
// expect: pass
module m;
  real r = 1.5;
  shortreal s = 2.5;
  realtime t = 3.5;
  if ($bits(real) != 64) $error("real");
  if ($bits(shortreal) != 32) $error("shortreal");
  if ($bits(realtime) != 64) $error("realtime");
  localparam real P = 1.5 * 2;
  if (P != 3.0) $error("real arithmetic");
endmodule
