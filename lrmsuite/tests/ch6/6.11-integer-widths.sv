// lrm: 6.11
// expect: pass
// The built-in integer types have fixed widths.
module m;
  if ($bits(byte) != 8) $error("byte");
  if ($bits(shortint) != 16) $error("shortint");
  if ($bits(int) != 32) $error("int");
  if ($bits(longint) != 64) $error("longint");
  if ($bits(integer) != 32) $error("integer");
  if ($bits(time) != 64) $error("time");
  if ($bits(bit) != 1 || $bits(logic) != 1 || $bits(reg) != 1) $error("one bit types");
endmodule
