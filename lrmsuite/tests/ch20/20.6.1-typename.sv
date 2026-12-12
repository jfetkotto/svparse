// lrm: 20.6.1 20.6
// expect: pass
// $typename gives a type's name as a string, the same for equal types and
// different for others.
module m;
  typedef logic [7:0] byte_t;
  byte_t v;
  if ($typename(int) != "int") $error("int is %s", $typename(int));
  if ($typename(v) != $typename(logic [7:0])) $error("typedef resolves to its type");
  if ($typename(v) == $typename(logic [3:0])) $error("widths differ");
endmodule
