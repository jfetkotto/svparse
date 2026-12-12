// lrm: 26.3
// expect: pass
package p; int a; endpackage
module m;
  import p::*;
  int a;
  initial a = 1;
endmodule
