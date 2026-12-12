// lrm: 18.7 18.7.1
// expect: pass
module m;
  class C; rand int a, b; int lim; endclass
  C c;
  int ok, lim;
  initial begin
    c = new;
    ok = c.randomize() with { a > 0; b < a; };
    ok = c.randomize(a) with { a > 5; };
    ok = c.randomize() with { a < local::lim; };
    ok = c.randomize() with (a) { a < lim; };
    ok = c.randomize() with { a inside {[1:5]}; };
    ok = c.randomize() with { };
  end
endmodule
