// lrm: 13.4.2 9.2.2.2
// expect: error
// kind: semantic
// error-line: 13
// As with instances that are the same: f is declared once, in the package.
package p;
  function int f(int a);
    f = a + 1;
  endfunction
endpackage
module m #(int N = 0) (); import p::*;
  int a, b;
  always_comb b = f(a) + N;
endmodule
module top;
  m x ();
  m #(1) y ();
endmodule
