// lrm: A.6.7.1
// expect: pass
module m;
  typedef union tagged { int I; struct { int a; int b; } S; void V; } u_t;
  u_t u; int x;
  initial begin
    if (u matches tagged I) ;
    if (u matches tagged I .n) ;
    if (u matches tagged I 5) ;
    if (u matches tagged S '{a: .p, b: .q}) ;
    if (u matches tagged S '{.p, .q}) ;
    if (u matches tagged V) ;
    if (u matches tagged I .*) ;
    if (x matches 5) ;
    if (x matches .*) ;
    if (u matches tagged I .n &&& n > 1) ;
    case (u) matches tagged I .n: ; tagged V: ; default: ; endcase
    x = u matches tagged I .n ? n : 0;
  end
endmodule
