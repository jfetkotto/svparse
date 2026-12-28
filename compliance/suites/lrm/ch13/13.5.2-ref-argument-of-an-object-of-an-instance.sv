// lrm: 13.5.2, 23.10
// expect: pass
module s #(parameter int N = 2) ();
  class node;
    logic [N-1:0] q;
    function automatic void f(ref logic [N-1:0] x);
      x = q;
    endfunction
  endclass
  node k = new;
endmodule
module m;
  s #(5) u ();
  logic [4:0] v;
  function automatic void g(ref logic [4:0] x);
    x = '0;
  endfunction
  initial begin
    u.k.f(v);
    g(u.k.q);
  end
endmodule
