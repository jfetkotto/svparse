// lrm: 6.18 26.3
// expect: pass
// A typedef may give a type reached by a qualified name the same simple name:
// the qualified name refers to the package's, the compilation unit's or the
// class's type, not to the typedef being declared.
package q; typedef logic [4:0] a_t; endpackage
typedef logic [6:0] u_t;
class K; typedef logic [2:0] k_t; endclass
module m;
  typedef q::a_t a_t;
  typedef $unit::u_t u_t;
  typedef K::k_t k_t;
  a_t x;
  u_t y;
  k_t z;
  if ($bits(a_t) != 5) $error("a_t");
  if ($bits(u_t) != 7) $error("u_t");
  if ($bits(k_t) != 3) $error("k_t");
endmodule
