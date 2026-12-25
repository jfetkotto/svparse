// lrm: 8.25 26.3
// expect: pass
// p::X and q::X are two types, so Box#(q::X) and the Box#(p::X) its width is
// found through are two specializations.
package p;
  class X;
    logic [7 : 0] v;
  endclass
endpackage
package q;
  class Box #(type T = int);
    static T t;
    typedef logic [$bits(t.v) : 0] A;
    A v;
  endclass
  class X;
    static Box#(p::X) h;
    typedef logic [$bits(h.v) - 1 : 0] A;
    A v;
  endclass
endpackage
module m;
  q::Box#(q::X) b;
  localparam int S = $bits(b.v);
  if (S != 10) $error("8, then 9, then 10");
endmodule
