// lrm: 13.5.2 13.4.2 26.2
// expect: pass
// A ref argument needs an automatic subroutine, which one in an automatic package is.
package automatic p;
  function void f(ref int a);
    a = a + 1;
  endfunction
endpackage
module top;
  int v;
  initial p::f(v);
endmodule
