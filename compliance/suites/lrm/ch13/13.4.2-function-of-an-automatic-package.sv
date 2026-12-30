// lrm: 13.4.2 9.2.2.2 26.2
// expect: pass
// A function in a package declared automatic is automatic without saying so.
package automatic p;
  function int f(int a);
    f = a + 1;
  endfunction
endpackage
module m #(int N = 0) (); import p::*;
  int a, b;
  int c;
  always_comb c = f(b);
  always_comb b = f(a) + N;
endmodule
module top;
  m x ();
  m #(1) y ();
endmodule
