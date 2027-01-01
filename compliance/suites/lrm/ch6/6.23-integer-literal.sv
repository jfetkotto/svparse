// lrm: 6.23 5.7.1
// expect: pass
// A signed integer literal is a signed logic vector even when every bit
// is known. At 32 bits it matches integer (LRM 6.11.2, 6.22.1 e).
module top;
  if (type(1) != type(integer)) $error("decimal literal");
  if (type(32'sd1) != type(integer)) $error("sized decimal literal");
  if (type(int'(1)) != type(int)) $error("explicit two-state cast");
endmodule
