// lrm: A.3.4
// expect: pass
// Every built-in gate and switch keyword is a gate type.
module m;
  wire a, b, c, y;
  and (y, a, b); nand (y, a, b); nor (y, a, b); or (y, a, b); xor (y, a, b); xnor (y, a, b);
  buf (y, a); not (y, a);
  bufif0 (y, a, b); bufif1 (y, a, b); notif0 (y, a, b); notif1 (y, a, b);
  nmos (y, a, b); pmos (y, a, b); rnmos (y, a, b); rpmos (y, a, b);
  cmos (y, a, b, c); rcmos (y, a, b, c);
  tran (a, b); rtran (a, b); tranif0 (a, b, c); tranif1 (a, b, c); rtranif0 (a, b, c); rtranif1 (a, b, c);
  pullup (y); pulldown (y);
endmodule
