// lrm: A.3
// expect: pass
module m;
  wire y, a, b, en;
  and (y, a, b);
  bufif1 (y, a, en);
  pullup (y);
  nmos g (y, a, en);
  tran (a, b);
endmodule
