// lrm: 6.24.1
// expect: pass
// A size cast gives what a packed array of that size holds after being assigned
// the expression, whose own signedness passes through.
module m;
  localparam int N = 16;
  if (16'(8'hff + 8'h1) != 256) $error("literal size");
  if (N'(8'hff + 8'h1) != 256) $error("parameter size");
  if ((N + 1)'(8'hff * 8'hff) != 65025) $error("expression size");
  if (40'(32'hffffffff + 1) != 40'h1_0000_0000) $error("past 32 bits");
  if (16'(4'sb1111) != -1) $error("signed operand");
  if (16'(4'b1111) != 15) $error("unsigned operand");
  if (16'(-(4'sd8)) != 8) $error("least value negated");
  if (16'(16'(8'hff + 8'h1) - 8'h1) != 255) $error("nested");
  if (16'(8'(4'hf + 4'h1) + 8'hff) != 271) $error("carry of both");
  if (16'(1'bx ? 4'hf + 4'h1 : 4'h0) !== 16'b0000_0000_000x_0000) $error("unknown bit");

  // A size smaller than the operand's drops bits of a sum that kept them.
  if (4'(8'hff + 8'h1) != 0) $error("cut");
  if (8'(16'h1ff >> 4) != 31) $error("cut after the shift");
endmodule
