// lrm: 18.7 13.5
// expect: pass
// In "h.randomize() with { ... }" a name is looked up first in the class of
// h (LRM 18.7): o.v, g[1].v and f are the class's own handles and function,
// though the module has an instance o, a generate block g and a variable f
// whose v and f are not tasks or functions. With "with (x, g)" the listed g
// is the class's too.
class Dd;
  function int v(int a); return a; endfunction
endclass
class C;
  rand int x;
  Dd o, g[2];
  function int f(int a); return a; endfunction
  function new(); o = new; g[0] = new; g[1] = new; endfunction
endclass
module leaf;
  int v;
endmodule
module m;
  leaf o();
  for (genvar i = 0; i < 2; i++) begin : g
    int v;
  end
  int f;
  C h;
  initial begin
    h = new;
    void'(h.randomize() with { x < o.v(1); });
    void'(h.randomize() with { x < g[1].v(1); });
    void'(h.randomize() with { x < f(1); });
    void'(h.randomize() with (x, g) { x < g[1].v(1); });
  end
endmodule
