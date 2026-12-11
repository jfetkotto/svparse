// lrm: 5.7.1
// expect: pass
// A sign before the size is a unary operator on the literal.
module m;
  if (-8'sd1 != -1) $error("unary minus");
  if (+8'd5 != 5) $error("unary plus");
  if (-4'sb0001 != -1) $error("signed");
endmodule
