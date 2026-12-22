// lrm: 26.3
// expect: error
// kind: semantic
// error-line: 11
// The right-hand side of the typedef is above its name, so it finds p::d_t
// through the wildcard import, which makes d_t locally visible in m. The
// typedef then declares d_t again in m, which is illegal.
package p; typedef int d_t; endpackage
module m;
  import p::*;
  typedef d_t d_t;
  d_t v;
endmodule
