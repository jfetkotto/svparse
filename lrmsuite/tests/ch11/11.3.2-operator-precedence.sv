// lrm: 11.3.2
// expect: pass
module m;
  if (1 + 2 * 3 != 7) $error("mul before add");
  if ((1 + 2) * 3 != 9) $error("parens");
  if (2 ** 3 ** 2 != 64) $error("power is left associative: (2**3)**2 = 64");
  if (!(1 << 2 + 1 == 8)) $error("add before shift");
  if (!(1 | 2 & 3 == 3)) $error("== binds tighter than &");
  if ((4 > 3 == 1) != 1) $error("relational before equality");
  if ((1 ? 2 : 3 ? 4 : 5) != 2) $error("conditional right associative");
  if ((-2 ** 2) != 4) $error("unary minus binds tighter than **");
endmodule
