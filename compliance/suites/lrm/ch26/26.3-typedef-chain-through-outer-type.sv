// lrm: 26.3 6.18
// expect: pass
// b_t names the outer a_t, as the local a_t is declared below it; the local a_t
// is then b_t, which is no cycle.
typedef logic [2:0] a_t;
class K;
  typedef a_t b_t;
  typedef b_t a_t;
  a_t v;
endclass
module m;
  typedef a_t b_t;
  typedef b_t a_t;
  a_t v;
  if ($bits(a_t) != 3) $error("a_t");
  if ($bits(K::a_t) != 3) $error("K::a_t");
endmodule
