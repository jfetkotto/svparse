// lrm: 26.3 26.5
// expect: error
// kind: semantic
package p; int a; endpackage
package q; int a; endpackage
module m;
  import p::*;
  import q::*;
  initial a = 1;
endmodule
