// lrm: 6.19 8.24 8.25
// expect: error
// kind: semantic
// error-line: 11
// N is 1 in the specialization.
module top;
  class C #(int N = 2);
    extern function int f();
  endclass
  function int C::f();
    enum {A = N, B = 1} v;
    v = B;
    return v;
  endfunction
  C #(1) c = new;
  int x;
  initial x = c.f();
endmodule
