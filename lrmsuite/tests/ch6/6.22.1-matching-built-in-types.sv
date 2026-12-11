// lrm: 6.22.1
// expect: pass
// A built-in type matches every other occurrence of itself, and a simple
// typedef renames it.
module m;
  typedef bit node;
  typedef node node2;
  bit a; node b; node2 c;
  if (type(a) != type(b)) $error("bit vs node");
  if (type(b) != type(c)) $error("node vs node2");
  if (type(int) != type(int)) $error("int");
  if (type(int) == type(longint)) $error("int vs longint");
endmodule
