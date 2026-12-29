// lrm: 13.4.2 9.2.2.2
// expect: pass
// Each call has a result of its own.
package p;
  function automatic int f(int a);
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
