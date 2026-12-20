// lrm: 8.25 6.22.1
// expect: pass
// A typedef of an enum matches the enum (6.22.1 b), so the specializations
// written with either are one type (8.25 a).
package a; typedef enum {X, Y} e_t; endpackage
module m;
  typedef a::e_t f_t;
  class C #(type T = int); T v; endclass
  C #(a::e_t) ca;
  C #(f_t) cf;
  initial begin
    cf = new; ca = cf; ca.v = a::X;
  end
endmodule
