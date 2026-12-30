// lrm: 13.4.2 9.2.2.2
// expect: error
// kind: semantic
// error-line: 14
// f is static, so its result is one variable that "shall be shared across all
// uses of the function", and the always_comb of each instance assigns it.
package p;
  function int f(int a);
    f = a + 1;
  endfunction
endpackage
module m import p::*; ();
  int a, b;
  always_comb b = f(a);
endmodule
module top;
  m x ();
  m y ();
endmodule
