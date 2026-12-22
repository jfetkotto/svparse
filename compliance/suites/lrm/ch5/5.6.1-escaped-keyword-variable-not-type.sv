// lrm: 5.6.1
// expect: pass
// A variable or net named by an escaped keyword is a user-defined identifier,
// so the keyword written plainly still names the built-in type.
module m;
  logic \int , \bit , \byte , \shortint , \longint , \integer , \time ;
  logic \real , \shortreal , \realtime , \string , \reg ;
  wire \logic ;
  int a; bit b; byte c; shortint d; longint e; integer f; time g;
  real h; shortreal i; realtime j; string k; reg l; logic n;
  function int twice(int v);
    return 2 * v;
  endfunction
  assign \logic = 1'b1;
  initial begin
    a = twice(1); b = 0; c = 0; d = 0; e = 0; f = 0; g = 0;
    h = 0.0; i = 0.0; j = 0.0; k = "s"; l = 0; n = \logic ;
    \int = a[0]; \bit = b; \byte = c[0]; \shortint = d[0]; \longint = e[0];
    \integer = f[0]; \time = g[0]; \real = 0; \shortreal = 0; \realtime = 0;
    \string = 0; \reg = l;
  end
endmodule
