// lrm: 28.4
// expect: pass
module m;
  wire y1, y2, y3, y4, y5, y6, a, b, c;
  and  g1 (y1, a, b, c);
  nand g2 (y2, a, b);
  or   g3 (y3, a, b);
  nor  g4 (y4, a, b);
  xor  g5 (y5, a, b, c);
  xnor g6 (y6, a, b);
endmodule
