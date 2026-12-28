// lrm: 6.22, 23.6, 23.8
// expect: pass
module a;
  typedef enum {A, B} state_t;
  typedef struct {int a; state_t s [2];} pair_t;
  state_t e;
  pair_t p, q [2];
  if (1) begin : g
    state_t e;
  end
  function state_t f();
    return A;
  endfunction
  initial begin : bl
    static state_t x;
    a.e = A;
    g.e = a.e;
    bl.x = g.e;
  end
endmodule
module m;
  a u ();
  initial begin
    u.g.e = u.e;
    u.e = m.u.B;
    u.e = u.p.s[1];
    u.p.s[0] = u.f();
    u.p = u.q[0];
  end
endmodule
