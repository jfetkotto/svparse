// lrm: 8.25 6.22.1
// expect: error
// kind: semantic
// error-line: 15
// Two enums named e_t, declared in two packages, are not matching types
// (6.22.1), so the specializations they give are two types (8.25) though
// both print as C#(e_t).
package a; typedef enum {X, Y} e_t; endpackage
package b; typedef enum {P, Q} e_t; endpackage
module m;
  class C #(type T = int); T v; endclass
  C #(a::e_t) ca;
  C #(b::e_t) cb;
  initial begin
    cb = new; ca = cb;
  end
endmodule
