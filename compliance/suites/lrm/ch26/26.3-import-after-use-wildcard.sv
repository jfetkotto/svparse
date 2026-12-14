// lrm: 26.3
// expect: error
// kind: semantic
// error-line: 9
// A wildcard import makes a name potentially visible only after the import, so
// a reference before it finds nothing.
package p; int a; endpackage
module m;
  initial a = 1;
  import p::*;
endmodule
