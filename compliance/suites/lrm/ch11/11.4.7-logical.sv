// lrm: 11.4.7
// expect: pass
module m;
  if ((2 && 3) !== 1 || (0 || 0) !== 0 || (!5) !== 0 || (!0) !== 1) $error("basic");
  if ((1'bx && 1'b0) !== 1'b0) $error("x and 0");
  if ((1'bx || 1'b1) !== 1'b1) $error("x or 1");
  if ((1'bx && 1'b1) !== 1'bx) $error("x and 1");
  if ((!1'bx) !== 1'bx) $error("not x");
  if ((4'b0x00 && 1) !== 1'bx) $error("vector with x and no 1");
endmodule
