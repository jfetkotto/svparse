// lrm: 20.6.1 9.2.2.2 13.4.2
// expect: pass
// The operand of $typename is "never evaluated", so the initial does not call f.
module top;
  int x;
  function int f(input int a); f = a; endfunction
  always_comb x = f(1);
  initial $display("%s", $typename(f(2)));
endmodule
