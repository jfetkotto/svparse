// lrm: 13.5.2, 23.10
// expect: error
// kind: semantic
// error-line: 16
module s #(parameter int N = 2) ();
  class node;
    function automatic void f(ref logic [N-1:0] x);
      x = '0;
    endfunction
  endclass
  node k = new;
endmodule
module m;
  s #(5) u ();
  logic [1:0] v;
  initial u.k.f(v);
endmodule
