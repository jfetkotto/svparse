// lrm: 13.4.1
// expect: pass
module m;
  typedef struct { int a; int b; } s_t;
  function s_t mk(int a); mk.a = a; mk.b = 0; endfunction
  s_t s;
  int n;
  initial begin s = mk(1); n = mk(2).a; end
endmodule
