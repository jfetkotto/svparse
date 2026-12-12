// lrm: 5.7.1
// expect: pass
// A value wider than its size is truncated from the left; a shorter one is
// zero extended, or x/z extended if its leftmost digit is x or z.
module m;
  if (4'hFF != 4'hF) $error("truncate");
  if (8'h1 !== 8'h01) $error("zero extend");
  if (8'hx1 !== 8'bxxxx_0001) $error("x extend");
  if (8'hz1 !== 8'bzzzz_0001) $error("z extend");
  if (4'sb1 !== 4'b0001) $error("signed zero extend");
endmodule
