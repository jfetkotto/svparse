// lrm: 26.3
// expect: error
// kind: semantic
// error-line: 10 11
// Once a reference has made a wildcard-imported name locally visible, a later
// declaration of the same name in that scope is illegal.
package p; int a; endpackage
module m;
  import p::*;
  initial a = 1;
  int a;
endmodule
