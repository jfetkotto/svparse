// lrm: 18.5.13.1 18.5.13
// expect: pass
// Of two conflicting soft constraints the later one wins, so randomize
// succeeds and x is 2.
module m;
  class C;
    rand int x;
    constraint c1 { soft x == 1; }
    constraint c2 { soft x == 2; }
  endclass
  initial begin
    C c = new;
    if (!c.randomize()) $error("randomize failed");
    if (c.x != 2) $error("x is %0d", c.x);
  end
endmodule
