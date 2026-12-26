// lrm: 8.24 8.25 6.19
// expect: pass
// The method is of each specialization, and N is 2 in the only one there is.
class C #(int N = 1);
  extern function int f();
endclass
function int C::f();
  enum {A = N, B = 1} v;
  v = B;
  return v;
endfunction
module top;
  C #(2) c = new;
  int x;
  initial x = c.f();
endmodule
