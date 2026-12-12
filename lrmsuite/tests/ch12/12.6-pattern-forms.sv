// lrm: 12.6
// expect: pass
module m;
  typedef struct { int a; int b; } s_t;
  typedef union tagged { int I; s_t S; void V; } u_t;
  u_t u; s_t s; int r, x;
  initial begin
    if (u matches tagged I .n) r = n;
    if (u matches tagged I 5) r = 1;
    if (u matches tagged S '{a: .p, b: .q}) r = p + q;
    if (u matches tagged S '{.p, .q}) r = p;
    if (u matches tagged V) r = 0;
    if (s matches '{1, 2}) r = 1;
    if (u matches tagged I .n &&& (n > 3)) r = n;
    if (u matches tagged I .* ) r = 1;
    if (x matches 5) r = 1;
    if (x matches .*) r = 1;
    if (x matches .y) r = y;
  end
endmodule
