// lrm: 18.6 18.6.1 18.6.2 18.6.3
// expect: pass
module m;
  class C;
    rand int a;
    function void pre_randomize(); endfunction
    function void post_randomize(); endfunction
  endclass
  C c;
  int ok;
  initial begin
    c = new;
    ok = c.randomize();
    ok = c.randomize(a);
    ok = c.randomize(null);
    void'(c.randomize());
    assert (c.randomize());
    if (!c.randomize()) $error("fail");
  end
endmodule
