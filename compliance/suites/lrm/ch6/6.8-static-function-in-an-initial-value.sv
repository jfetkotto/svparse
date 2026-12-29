// lrm: 6.8 9.2.2.2 9.5
// expect: pass
// The initial value of a static variable is set before any procedure is started, by
// no process.
module top;
  function int f(input int a); f = a; endfunction
  int x, y = f(2);
  always_comb x = f(1);
  initial $display(y);
endmodule
