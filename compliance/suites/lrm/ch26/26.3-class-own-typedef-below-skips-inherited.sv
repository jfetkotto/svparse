// lrm: 26.3 8.15
// expect: pass
// D declares a_t itself, replacing the a_t it would inherit from B. Above that
// declaration a_t is not yet declared in D, and the inherited one is replaced,
// so the name is the a_t of the compilation unit, an int.
typedef int a_t;
class B;
  typedef shortint a_t;
endclass
class D extends B;
  localparam int W = $bits(a_t);
  typedef byte a_t;
endclass
module m;
  if (D::W != 32) $error("W");
  if ($bits(D::a_t) != 8) $error("D::a_t");
endmodule
