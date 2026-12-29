// lrm: 23.11 26.3
// expect: error
// kind: semantic
// error-line: 15
package p;
  int c;
endpackage
module chk; endmodule
module m;
  import p::c;
endmodule
module top;
  m u();
endmodule
bind top.u chk c();
