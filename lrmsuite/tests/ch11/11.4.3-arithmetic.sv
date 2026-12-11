// lrm: 11.4.3
// expect: pass
module m;
  if (7 / 2 != 3) $error("div truncates");
  if (-7 / 2 != -3) $error("div truncates toward zero");
  if (7 % 3 != 1 || -7 % 3 != -1 || 7 % -3 != 1) $error("modulus takes sign of the first operand");
  if (2 ** 10 != 1024) $error("power");
  if (2 ** -1 != 0) $error("integer power with negative exponent");
  if ((-1) ** 3 != -1) $error("negative base");
  if (0 ** 0 != 1) $error("0**0");
  if ((1 / 0) !== 32'bx) $error("divide by zero is x");
endmodule
