// lrm: 7.12 13.5
// expect: pass
// In an array method's with clause the iterator, item or the name given, is
// in scope (LRM 7.12), so a function reached through an instance array
// element or a generate iteration may take a member of it as its argument
// (LRM 13.5).
module sub;
  function int f(int a); return a; endfunction
endmodule
module m;
  sub u[2]();
  for (genvar i = 0; i < 2; i++) begin : g
    function int f(int a); return a; endfunction
  end
  typedef struct { int v; } s_t;
  s_t q[$], qq[$];
  int r;
  initial begin
    r = q.sum() with (u[1].f(item.v));
    qq = q.find(x) with (u[1].f(x.v) > 0);
    r = q.sum() with (g[1].f(item.v));
  end
endmodule
