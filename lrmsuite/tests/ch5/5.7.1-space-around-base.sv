// lrm: 5.7.1
// expect: pass
// White space may separate the size from the base and the base from the
// digits.
module m;
  if (4 'b1010 != 10) $error("size gap");
  if (4'b 1010 != 10) $error("digit gap");
  if (4 'b 1010 != 10) $error("both gaps");
  if (8 'hFF != 255) $error("h");
  if ('h 10 != 16) $error("unsized");
endmodule
