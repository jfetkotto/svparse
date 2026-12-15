// lrm: 5.7.1
// expect: pass
// x and z (and ? for z) are digits in b, o and h; a lone x or z fills the
// whole width, and "_" separates digits.
module m;
  if (4'bx01z !== 4'bx01z) $error("x z");
  if (8'bx !== 8'bxxxxxxxx) $error("x fill");
  if (8'bz !== 8'bzzzzzzzz) $error("z fill");
  if (8'bz1 !== 8'bzzzzzzz1) $error("z extend");
  if (8'b01 !== 8'b00000001) $error("zero extend");
  if (8'b1???_0000 !== 8'b1zzz_0000) $error("question mark");
  if (12'hf_f_f !== 12'hfff) $error("underscore");
  if (6'ox7 !== 6'bxxx111) $error("octal x");
  if (4'hX !== 4'bxxxx) $error("uppercase X");
  if (4'Hz !== 4'bzzzz) $error("uppercase Z");
endmodule
