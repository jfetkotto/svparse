// lrm: 13.5.2
// expect: pass
module s #(parameter int N = 1) ();
  function automatic void f(ref logic [N-1:0] x);
    x = '0;
  endfunction
  logic [7:0] v;
  initial f(v);
endmodule
module m;
  s #(8) u ();
endmodule
