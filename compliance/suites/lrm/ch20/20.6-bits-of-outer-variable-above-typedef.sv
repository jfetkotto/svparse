// lrm: 20.6 26.3
// expect: pass
// $bits takes an expression or a data type. Above the typedef of a_t the name
// is the variable of the compilation unit, an int.
int a_t;
module m;
  localparam int W = $bits(a_t);
  typedef byte a_t;
  a_t y;
  if (W != 32) $error("W");
  if ($bits(y) != 8) $error("y");
endmodule
