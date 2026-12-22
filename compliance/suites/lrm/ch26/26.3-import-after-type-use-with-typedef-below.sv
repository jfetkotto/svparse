// lrm: 26.3 6.18
// expect: error
// kind: semantic
// error-line: 10
// The wildcard import comes after the reference, so it supplies nothing to
// it, and nothing else declares a_t before the reference: the typedef below is
// used before its declaration.
package p; typedef shortint a_t; endpackage
module m;
  a_t z;
  import p::*;
  typedef byte a_t;
  initial $display(z);
endmodule
