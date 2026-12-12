// lrm: A.2.2.2
// expect: pass
// Drive strengths pair a 0 and a 1 strength; a trireg takes a charge
// strength.
module m;
  wire (strong0, weak1) w3 = 1'b1;
  wire (pull1, highz0) w4 = 1'b1;
  trireg (medium) tr;
  trireg (small) tr2;
endmodule
