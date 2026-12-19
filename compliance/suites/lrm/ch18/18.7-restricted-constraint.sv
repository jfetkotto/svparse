// lrm: 18.7
// expect: pass
// Listed names resolve into the object's class, others in the scope of the
// call. ("with ()" is left out: the LRM does not say whether parentheses
// with no identifier_list make the block restricted.)
module m;
  class C; rand int y; rand int w; int lim; endclass
  C c;
  int ok, lim;
  initial begin
    c = new;
    ok = c.randomize() with (y) { y < lim; };
    ok = c.randomize() with (y, w) { y < w; w < lim; };
    ok = c.randomize() with (y) { y < local::lim; };
  end
endmodule
