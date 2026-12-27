// lrm: 11.4.13 11.6.1 11.8.1
// expect: pass
module m;
  // Each comparison is one with ==?, or >= and <=, which works both of its
  // operands out in the width of the wider.
  if ((4'hf + 4'h1) inside {0}) $error("the carry is lost");
  if (!((4'hf + 4'h1) inside {5'd16})) $error("a wider member");
  if (!((4'hf + 4'h1) inside {[5'd15:5'd17]})) $error("a wider range");
  if (!((4'hf + 4'h1) inside {5'b1?000})) $error("a wider wildcard");
  if (!((4'hf + 4'h1) inside {4'h0})) $error("a member of the same width");
  if (!(5'd16 inside {4'hf + 4'h1})) $error("a member that carries");
  if (!(4'hf inside {'1})) $error("a member that fills");
  // Signed only if both are.
  if (!(4'shf inside {8'shff})) $error("both signed");
  if (4'shf inside {8'hff}) $error("one unsigned");
  if (!(4'shf inside {8'h0f})) $error("one unsigned, extended with zeros");
  if (!(4'shf inside {[-8'sd2:8'sd0]})) $error("a signed range");
endmodule
