// lrm: 11.4.8
// expect: pass
module m;
  if ((4'b1100 & 4'b1010) !== 4'b1000) $error("and");
  if ((4'b1100 | 4'b1010) !== 4'b1110) $error("or");
  if ((4'b1100 ^ 4'b1010) !== 4'b0110) $error("xor");
  if ((4'b1100 ~^ 4'b1010) !== 4'b1001) $error("xnor");
  if ((4'b1100 ^~ 4'b1010) !== 4'b1001) $error("xnor");
  if ((~4'b1100) !== 4'b0011) $error("not");
  if ((4'b1x0z & 4'b1111) !== 4'b1x0x) $error("x and z");
  if ((4'b11 & 8'hFF) !== 8'h03) $error("operands extend");
endmodule
