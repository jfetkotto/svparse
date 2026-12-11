// lrm: 6.18 26.3
// expect: pass
package p;
  typedef logic [3:0] nibble_t;
endpackage
module m;
  import p::*;
  nibble_t n;
  p::nibble_t k;
  if ($bits(n) != 4 || $bits(k) != 4) $error("package typedef");
endmodule
