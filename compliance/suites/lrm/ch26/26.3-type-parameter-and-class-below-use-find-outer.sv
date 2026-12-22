// lrm: 26.3 6.20.3
// expect: pass
// A local type parameter and a class declared below a reference are not yet
// visible to it, so the reference names the type of the same name in the
// compilation unit.
typedef int a_t;
typedef int C;
module m;
  localparam int W = $bits(a_t);
  localparam int X = $bits(C);
  localparam type a_t = byte;
  class C;
  endclass
  if (W != 32) $error("W");
  if (X != 32) $error("X");
  if ($bits(a_t) != 8) $error("a_t");
  C c;
endmodule
