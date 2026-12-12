// lrm: 28.6
// expect: pass
module m;
  wire y1, y2, y3, y4, d, en;
  bufif1 b1 (y1, d, en);
  bufif0 b0 (y2, d, en);
  notif1 n1 (y3, d, en);
  notif0 n0 (y4, d, en);
endmodule
