// lrm: 23.11 26.3
// expect: pass
package p;
  int c;
endpackage
module chk; endmodule
module m;
  import p::*;
endmodule
module top;
  m u();
endmodule
bind top.u chk c();
