// lrm: 26.3 6.18
// expect: pass
// A typedef does not see itself: the name on its right-hand side, and in its
// dimensions, is looked up among what is declared before it, so it finds the
// type of the same name in an enclosing scope. Each local type is then an
// array of the outer one.
typedef logic [5:0] w_t;
class K;
  typedef w_t w_t [2];
  w_t v;
endclass
interface i;
  typedef w_t w_t [3];
  w_t v;
  if ($bits(w_t) != 18) $error("interface w_t");
endinterface
module m;
  typedef w_t w_t [$bits(w_t)];
  w_t v;
  if ($bits(w_t) != 36) $error("module w_t");
  if (1) begin : g
    typedef w_t w_t [2];
    w_t u;
    if ($bits(w_t) != 72) $error("generate w_t");
  end
  i u ();
  K k;
  if ($bits(K::w_t) != 12) $error("class w_t");
endmodule
