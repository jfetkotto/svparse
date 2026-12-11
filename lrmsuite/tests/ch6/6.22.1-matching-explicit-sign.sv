// lrm: 6.22.1
// expect: pass
// A modifier that does not change the default sign matches the plain type.
module m;
  typedef byte signed MY_CHAR;
  typedef int signed MY_INT;
  typedef bit unsigned [3:0] NIB;
  if (type(MY_CHAR) != type(byte)) $error("byte signed");
  if (type(MY_INT) != type(int)) $error("int signed");
  if (type(NIB) != type(bit [3:0])) $error("bit unsigned");
  if (type(byte unsigned) == type(byte)) $error("unsigned byte is not byte");
endmodule
