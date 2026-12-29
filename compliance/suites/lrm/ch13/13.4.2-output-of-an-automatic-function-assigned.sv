// lrm: 13.4.2 9.2.2.2
// expect: pass
module top;
  int x, y;
  function automatic void f(input int a, output int o); o = a; endfunction
  always_comb f(1, x);
  always_comb f(2, y);
endmodule
