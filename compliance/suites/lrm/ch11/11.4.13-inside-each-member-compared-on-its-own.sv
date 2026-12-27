// lrm: 11.4.13 11.4.6
// expect: pass
module m;
  // The value is "the OR reduction of all the comparisons in the set with the
  // expression on the left-hand side", so the width and sign of one member are
  // nothing to how another is compared.
  if (((4'hf + 4'h1) inside {4'h0, 32'd99}) !== ((4'hf + 4'h1 ==? 4'h0) | (4'hf + 4'h1 ==? 32'd99))) $error("widths");
  if ((4'shf inside {8'shff, 8'h01}) !== ((4'shf ==? 8'shff) | (4'shf ==? 8'h01))) $error("signs");
  if (!((4'hf + 4'h1) inside {4'h0, 32'd99})) $error("a wider member beside it");
  if (!(4'shf inside {8'shff, 8'h01})) $error("an unsigned member beside it");
endmodule
