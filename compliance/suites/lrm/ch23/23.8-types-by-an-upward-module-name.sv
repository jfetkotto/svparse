// lrm: 23.8, 6.22
// expect: pass
module leaf;
  initial begin
    mid.e = top.u.e;
    mid.ar = u.ar;
    top.u.ar = mid.ar;
    u.p = $root.top.u.p;
    mid.f(top.u.e);
  end
endmodule
module mid;
  typedef enum {A, B} state_t;
  typedef struct {int a;} pair_t;
  state_t e, ar [2];
  pair_t p;
  function automatic void f(ref state_t z);
  endfunction
  leaf l ();
endmodule
module top;
  mid u ();
endmodule
