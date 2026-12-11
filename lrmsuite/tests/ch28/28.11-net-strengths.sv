// lrm: 28.11 28.15
// expect: pass
module m;
  supply0 gnd;
  supply1 vdd;
  tri0 t0;
  tri1 t1;
  trireg (small) tr1;
  trireg (medium) tr2;
  trireg (large) #(1, 2, 3) tr3;
  trireg tr4;
  wire (strong0, weak1) w1 = 1'b1;
  wire (pull0, pull1) w2 = 1'b0;
  wire (supply0, strong1) w3 = 1'b0;
  wire (highz0, strong1) w4 = 1'b0;
  wire (strong0, highz1) w5 = 1'b0;
  wand wa;
  wor wo;
  triand ta;
  trior to;
  tri tt;
  uwire uw;
endmodule
