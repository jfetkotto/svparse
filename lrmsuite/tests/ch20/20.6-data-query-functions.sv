// lrm: 20.6 20.6.1 20.6.2 20.6.3
// expect: pass
module m;
  typedef struct { int a; bit [3:0] b; } s_t;
  s_t s;
  logic [7:0] v;
  string str;
  if ($bits(s_t) != 36) $error("bits of a struct");
  if ($bits(v) != 8) $error("bits");
  if ($bits(v + 1) != 32) $error("bits of an expression");
  if ($typename(v) != $typename(logic [7:0])) $error("typename of a vector");
  if ($typename(v) == $typename(logic [3:0])) $error("typename of another width");
  if ($typename(int) != "int") $error("typename int");
  if ($isunbounded($) != 1) $error("isunbounded");
  initial begin
    str = $typename(s);
    str = $typename(s_t);
  end
endmodule
