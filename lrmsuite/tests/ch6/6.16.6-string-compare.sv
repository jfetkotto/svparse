// lrm: 6.16.6 6.16
// expect: pass
// compare orders like C strcmp: negative, zero or positive.
module m;
  localparam string S = "Hello";
  if (S.compare("Hello") != 0) $error("equal");
  if (S.compare("Help") >= 0) $error("less");
  if (S.compare("Hell") <= 0) $error("greater");
endmodule
