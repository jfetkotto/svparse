// lrm: 11.7 5.7.1
// expect: pass
module m;
  if ((-8'd1 < 0) !== 1'b0) $error("an unsigned literal stays unsigned");
  if ((-8'sd1 < 0) !== 1'b1) $error("signed literal");
  if ((-'sb11 < 0) !== 1'b1) $error("'sb");
  if ((-1 < 0) !== 1'b1) $error("unsized decimal is signed");
  if (('d1 - 'd2 > 0) !== 1'b1) $error("'d is unsigned");
endmodule
