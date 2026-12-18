// lrm: A.3.2
// expect: pass
// Gates take a drive strength pair; pullup and pulldown take one strength.
module m;
  wire a, b, c, y;
  and (strong0, strong1) #1 u4 (y, a, b);
  pullup (strong1) (b);
  pulldown (weak0) (c);
endmodule
