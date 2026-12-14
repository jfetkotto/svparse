// lrm: 6.24.1
// expect: pass
// A cast has a type, a size or a sign in front of the tick and an expression
// in parentheses.
module m;
  typedef logic [3:0] nib_t;
  localparam int W = 6;
  if (int'(2.6) != 3) $error("int'");
  if (nib_t'(8'hAB) !== 4'hB) $error("typedef cast");
  if (8'(4'hF) !== 8'h0F) $error("size cast");
  if (W'(4'hF) !== 6'h0F) $error("parameter size cast");
  if (signed'(4'hF) != -1) $error("signed'");
  if (unsigned'(4'sb1111) != 15) $error("unsigned'");
  if (3'(8'hFF) !== 3'b111) $error("size cast truncates");
  if (real'(3) != 3.0) $error("real'");
  if (byte'(255) != -1) $error("byte'");
endmodule
