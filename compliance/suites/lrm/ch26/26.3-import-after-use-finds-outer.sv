// lrm: 26.3
// expect: pass
// A reference before a wildcard import does not see the package's name, so it
// finds the declaration in the enclosing compilation-unit scope.
package p; int a; endpackage
int a;
module m;
  initial a = 1;
  import p::*;
endmodule
