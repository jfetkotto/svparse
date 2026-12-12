// lrm: 11.4.3.1 11.8
// expect: pass
module m;
  localparam int S = -4;
  localparam bit [31:0] U = 32'd2;
  if ((S / 2) != -2) $error("signed division");
  if ((S / U) == -2) $error("an unsigned operand makes the division unsigned");
  if ((-4'sd4 / 4'sd2) != -2) $error("signed 4 bit");
endmodule
