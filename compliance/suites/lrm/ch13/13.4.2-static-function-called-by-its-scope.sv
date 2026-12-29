// lrm: 13.4.2 9.2.2.2 26.3
// expect: error
// kind: semantic
// error-line: 14
// The two processes assign the one result of f, however it is named.
package p;
  function int f(int a);
    f = a + 1;
  endfunction
endpackage
module top;
  int a, b, c;
  always_comb b = p::f(a);
  always_comb c = p::f(b);
endmodule
