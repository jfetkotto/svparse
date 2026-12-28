// lrm: 13.5.2, 8.25
// expect: pass
interface i #(int V = 1);
  function automatic void h(ref logic [V-1:0] v);
    v = '0;
  endfunction
endinterface
module s #(int N = 2);
  i #(N) j ();
  function automatic void g(ref logic [N-1:0] v);
    v = '0;
  endfunction
  class d #(int M = 1);
    function void f();
      logic [3:0] q;
      g(q);
      j.h(q);
    endfunction
  endclass
  d #(3) y;
endmodule
module m;
  s #(4) u ();
endmodule
