// lrm: 6.22.1
// expect: pass
// A vector with a predefined width matches one with the equivalent range
// [width-1:0] and the same state count and sign.
module m;
  typedef bit signed [7:0] BYTE;
  typedef bit signed [0:7] ETYB;
  if (type(BYTE) != type(byte)) $error("BYTE matches byte");
  if (type(ETYB) == type(byte)) $error("ETYB does not");
endmodule
