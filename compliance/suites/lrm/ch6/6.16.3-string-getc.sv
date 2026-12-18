// lrm: 6.16.3 6.16
// expect: pass
// getc returns a character's code, or 0 for an index out of range.
module m;
  localparam string S = "Hello";
  if (S.getc(1) != "e") $error("getc");
  if (S.getc(9) != 0) $error("getc out of range");
endmodule
