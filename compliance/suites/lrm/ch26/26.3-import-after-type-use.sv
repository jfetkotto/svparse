// lrm: 26.3
// expect: error
// kind: semantic
// error-line: 9
// A wildcard import makes a name potentially visible only from the import on,
// so the type name above it refers to nothing.
package p; typedef shortint a_t; endpackage
module m;
  a_t z;
  import p::*;
  initial $display(z);
endmodule
