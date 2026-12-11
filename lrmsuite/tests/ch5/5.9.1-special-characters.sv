// lrm: 5.9.1
// expect: pass
module m;
  if ("\n" != 8'h0A) $error("\\n");
  if ("\t" != 8'h09) $error("\\t");
  if ("\\" != 8'h5C) $error("backslash");
  if ("\"" != 8'h22) $error("quote");
  if ("\v" != 8'h0B) $error("\\v");
  if ("\f" != 8'h0C) $error("\\f");
  if ("\a" != 8'h07) $error("\\a");
  if ("\101" != 8'h41) $error("octal");
  if ("\x41" != 8'h41) $error("hex");
  if ("\x4a" != 8'h4A) $error("hex lower");
endmodule
