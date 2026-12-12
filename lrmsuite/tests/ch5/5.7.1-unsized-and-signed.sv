// lrm: 5.7.1
// expect: pass
// An unsized literal is at least 32 bits wide; "s" makes it signed. A plain
// decimal number is signed, a based one is not unless it says so.
module m;
  if ($bits('b1) != 32) $error("unsized width");
  if ($bits('hFFFF_FFFF_FFFF) < 48) $error("unsized wide");
  if ($signed(4'sb1111) != -1) $error("signed");
  if (4'sd7 != 7) $error("sd");
  if (-8'sd1 != -1) $error("neg sd");
  localparam int D = -1;
  if (D >= 0) $error("decimal is signed");
  if ((-4'd1) < 0) $error("based is unsigned");
endmodule
