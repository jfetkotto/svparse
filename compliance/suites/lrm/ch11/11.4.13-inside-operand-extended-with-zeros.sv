// lrm: 11.4.13 11.8.1 11.8.2
// expect: pass
module m;
  // Beside an unsigned member the left side is unsigned, and so is a narrower
  // signed operand in it: that is extended with zeros, not with its sign.
  if (!((4'shf | 8'sh00) inside {8'h0f})) $error("or");
  if ((4'shf | 8'sh00) inside {8'hff}) $error("or, extended with its sign");
  if (!((4'shf | 8'sh00) inside {8'shff})) $error("or, all signed");
  if (!((4'shf ^ 8'sh00) inside {16'h000f, 12'h0})) $error("xor, two widths");
  if (!((+(4'shf & 8'shff)) inside {16'h000f})) $error("unary plus");
  if (!((4'sh0 ? 5'sh1f : 1'sh1) inside {8'h1})) $error("conditional, second");
  if (!((1 ? 4'shf : 8'sh01) inside {8'h0f})) $error("conditional, first");
  if (!((1 ? 4'shf : 8'sh01) inside {16'h000f})) $error("conditional, wider");
  if (!((1 ? 4'shf : 8'sh01) inside {[16'h000e:16'h0010]})) $error("conditional, range");
  // Also if the member is narrower, so that the width stays.
  if ((1'sh1 ^ 4'shf) inside {3'h0}) $error("a narrower member");
  if (!((1'sh1 ^ 4'shf) inside {3'sh0})) $error("a narrower signed member");
endmodule
