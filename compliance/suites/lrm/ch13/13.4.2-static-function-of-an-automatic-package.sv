// lrm: 13.4.2 9.2.2.2 26.2
// expect: error
// kind: semantic
// error-line: 14
// The keyword static overrides the default of the package.
package automatic p;
  function static int f(int a);
    f = a + 1;
  endfunction
endpackage
module top;
  int a, b, c;
  always_comb b = p::f(a);
  always_comb c = p::f(b);
endmodule
