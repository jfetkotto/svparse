// lrm: 26.3
// expect: error
// kind: semantic
// A wildcard import does not take effect for a name already used locally
// before the import.
package p; int a; endpackage
module m;
  initial a = 1;
  import p::*;
  int a;
endmodule
