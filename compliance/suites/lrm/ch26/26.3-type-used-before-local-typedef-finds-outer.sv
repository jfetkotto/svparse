// lrm: 26.3 6.18
// expect: pass
// A type name used above a typedef of the same name in the same scope does not
// see that typedef yet: it names the type declared in the enclosing scope, in a
// declaration, a parameter's default and a $bits alike.
typedef logic [9:0] c_t;
module m #(parameter type P = c_t);
  localparam type T = c_t;
  localparam int W = $bits(c_t);
  c_t x;
  typedef byte c_t;
  c_t y;
  if ($bits(P) != 10) $error("P");
  if ($bits(T) != 10) $error("T");
  if (W != 10) $error("W");
  if ($bits(x) != 10) $error("x");
  if ($bits(y) != 8) $error("y");
endmodule
