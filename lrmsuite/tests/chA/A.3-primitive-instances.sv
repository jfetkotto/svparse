// lrm: A.3.1 A.3.2 A.3.3 A.3.4
// expect: pass
module m;
  wire a, b, c, y, y2;
  wire [3:0] v;
  and (y, a, b);
  and u1 (y, a, b);
  and #1 u2 (y, a, b), u3 (y2, a, b);
  and (strong0, strong1) #1 u4 (y, a, b);
  and u5 [3:0] (v, v, v);
  nand (y, a, b); nor (y, a, b); or (y, a, b); xor (y, a, b); xnor (y, a, b);
  buf (y, a); not (y, a);
  bufif0 (y, a, b); bufif1 (y, a, b); notif0 (y, a, b); notif1 (y, a, b);
  nmos (y, a, b); pmos (y, a, b); rnmos (y, a, b); rpmos (y, a, b);
  cmos (y, a, b, c); rcmos (y, a, b, c);
  tran (a, b); rtran (a, b); tranif0 (a, b, c); tranif1 (a, b, c); rtranif0 (a, b, c); rtranif1 (a, b, c);
  pullup (y); pulldown (y2);
  pullup (strong1) (b);
  pulldown (weak0, weak1) (c);
endmodule
