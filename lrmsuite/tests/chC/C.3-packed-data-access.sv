// lrm: C.3
// expect: pass
module m;
  typedef struct packed { logic [3:0] a; logic [3:0] b; } s_t;
  s_t s; logic [7:0] v;
  initial begin v = s; s = v; end
endmodule
