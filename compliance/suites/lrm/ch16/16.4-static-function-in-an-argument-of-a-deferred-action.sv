// lrm: 16.4 9.2.2.2 13.4.2
// expect: error
// kind: semantic
// error-line: 12
// Arguments "passed by value, including function calls, shall be fully evaluated at
// the instant the deferred assertion expression is evaluated".
module top(input logic c);
  int x;
  function int f(input int a); f = a; endfunction
  initial assert #0 (c) $display(f(2));

  always_comb x = f(1);
endmodule
