// lrm: 6.18 7.8
// expect: pass
module m;
  typedef c_t;
  typedef c_t q_t [$];
  typedef byte a_t [c_t];
  typedef int c_t;
  q_t q;
  a_t a;
  if ($bits(c_t) != 32) $error("c_t is int");
  if ($bits(a[0]) != 8) $error("a_t holds bytes");
endmodule
