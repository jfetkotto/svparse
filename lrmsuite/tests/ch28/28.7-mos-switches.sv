// lrm: 28.7
// expect: pass
module m;
  wire y1, y2, y3, y4, y5, y6, d, c;
  nmos n (y1, d, c);
  pmos p (y2, d, c);
  rnmos rn (y3, d, c);
  rpmos rp (y4, d, c);
  cmos cm (y5, d, c, c);
  rcmos rc (y6, d, c, c);
endmodule
