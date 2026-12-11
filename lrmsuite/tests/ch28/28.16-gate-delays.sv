// lrm: 28.16 28.16.1
// expect: pass
module m;
  wire a, b, y;
  and #(1:2:3) g1 (y, a, b);
  and #(1:2:3, 4:5:6) g2 (y, a, b);
  bufif1 #(1:2:3, 4:5:6, 7:8:9) g3 (y, a, b);
  wire #(1:2:3) d1;
  wire #5 d2;
  wire #(1, 2) d3;
  assign #(1:2:3) d1 = a;
endmodule
