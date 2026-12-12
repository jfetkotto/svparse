// lrm: 26.3 26.5
// expect: error
// kind: semantic
// error-line: 10
package p; int a; endpackage
package q; int a; endpackage
module m;
  import p::*;
  import q::*;
  initial a = 1;
endmodule
