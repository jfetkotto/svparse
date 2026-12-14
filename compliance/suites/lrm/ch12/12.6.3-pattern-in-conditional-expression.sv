// lrm: 12.6.3
// expect: pass
module m;
  typedef union tagged { int I; void V; } u_t;
  u_t u; int r;
  initial begin
    r = u matches tagged I .n ? n : 0;
    r = u matches tagged I .n &&& (n > 1) ? n : -1;
  end
endmodule
