// lrm: 18.11 18.11.1
// expect: pass
module m;
  class C; rand int a, b; endclass
  C c;
  int x;
  initial begin
    c = new;
    void'(c.randomize(a));
    void'(c.randomize(a, b));
    void'(c.randomize(null));
    void'(c.randomize(null) with { x > 0; });
    void'(c.randomize(a) with { a < b; });
  end
endmodule
