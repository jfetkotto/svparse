// lrm: 25.3, 6.22
// expect: pass
interface bus;
  typedef enum {A, B} state_t;
  typedef struct {int a;} pair_t;
  state_t e, ar [2], q [$];
  pair_t p;
  function automatic void f(ref state_t z);
  endfunction
endinterface
module sub (bus b);
endmodule
module mid (bus b);
  sub s (b);
endmodule
module m;
  bus i (), j [2] ();
  mid u (i), w (j[1]);
  initial begin
    i.e = u.b.e;
    i.ar = u.b.ar;
    u.b.q = u.s.b.q;
    u.s.b.p = i.p;
    i.f(u.b.e);
    u.b.f(i.e);
    j[1].ar = w.b.ar;
  end
endmodule
