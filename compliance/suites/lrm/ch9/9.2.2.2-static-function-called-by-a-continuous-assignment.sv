// lrm: 9.2.2.2 13.4.2 9.5 10.3
// expect: error
// kind: semantic
// error-line: 10
// "Each continuous assignment can also be considered its own thread" (9.5).
module top;
  int x, y;
  function int f(input int a); f = a; endfunction
  assign y = f(2);
  always_comb x = f(1);
endmodule
