// lrm: 13.5.2, 8.25
// expect: error
// kind: semantic
// error-line: 12
module s #(int N = 4);
  function automatic void g(ref logic [N-1:0] v);
    v = '0;
  endfunction
  class d #(int M = 1);
    function void f();
      logic [3:0] q;
      g(q);
    endfunction
  endclass
  d #(3) y;
endmodule
module m;
  s u ();
  s #(3) w ();
endmodule
