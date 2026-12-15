// lrm: 6.16.4 6.16
// expect: pass
// toupper returns an upper-case copy and leaves the string unchanged.
module m;
  localparam string S = "Hello";
  if (S.toupper() != "HELLO") $error("toupper");
  if (S != "Hello") $error("string changed");
endmodule
