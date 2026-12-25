// lrm: 8.25 6.20.3
// expect: pass
// Each cell of a list is another specialization of one class, so the width of
// the outermost is found through the same declarations again, and ends.
module m;
  class W #(int w = 1);
    typedef logic [w - 1 : 0] A;
  endclass
  class Nil;
    logic [7 : 0] v;
  endclass
  class Cons #(type T = Nil);
    static T t;
    typedef W#($bits(t.v) + 8)::A D;
    D v;
  endclass
  typedef Cons#(Nil) one;
  typedef Cons#(one) two;
  Cons#(Cons#(Nil)) a;
  Cons#(two) b;
  localparam int A = $bits(a.v);
  localparam int B = $bits(b.v);
  if (A != 24) $error("A is Nil and two cells");
  if (B != 32) $error("B is Nil and three cells");
endmodule
