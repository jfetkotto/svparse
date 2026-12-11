// lrm: 5.7.1
// expect: pass
// A based literal gives the size, the base (b, o, d or h, either case, with
// an optional s) and the digits.
module m;
  if (4'b1010 != 10) $error("b");
  if (6'o17 != 15) $error("o");
  if (8'd200 != 200) $error("d");
  if (16'hBEEF != 48879) $error("h");
  if (8'HFf != 255) $error("H");
  if (8'B1010_0101 != 165) $error("B");
  if (8'O377 != 255) $error("O");
  if (8'D12 != 12) $error("D");
endmodule
