// lrm: 16.4 9.2.2.2 13.4.2
// expect: error
// kind: semantic
// error-line: 11
// The expression is evaluated when the assertion "is processed", by the initial.
module top;
  int x;
  function int f(input int a); f = a; endfunction
  initial assert #0 (f(2) == 2);

  always_comb x = f(1);
endmodule
