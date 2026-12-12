// lrm: 28.3.1 28.3
// expect: pass
// The gate type keyword names a built-in gate or switch.
module m;
  wire a, b, c, y;
  wire [3:0] v, w;
  and (y, a, b);
  nmos (y, a, b);
  tran (a, b);
  pullup (y);
endmodule
