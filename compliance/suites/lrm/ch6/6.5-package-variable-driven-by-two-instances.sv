// lrm: 6.5 26.3
// expect: error
// kind: semantic
// error-line: 10
// There is one v, and each instance of m has a continuous assignment to it.
package p;
  logic v;
endpackage
module m import p::*; ();
  assign v = 1;
endmodule
module top;
  m a ();
  m b ();
endmodule
