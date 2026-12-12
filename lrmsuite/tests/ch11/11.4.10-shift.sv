// lrm: 11.4.10
// expect: pass
module m;
  localparam logic signed [7:0] S = 8'sb1000_0000;
  localparam logic [7:0] U = 8'b1000_0000;
  if ((U >> 1) !== 8'b0100_0000) $error("logical right");
  if ((U >>> 1) !== 8'b0100_0000) $error(">>> on unsigned is logical");
  localparam logic signed [7:0] SR = S >>> 1;
  if (SR !== 8'b1100_0000) $error(">>> on signed is arithmetic");
  if ((S >> 1) !== 8'b0100_0000) $error(">> on signed is logical");
  if ((8'b0000_0011 << 2) !== 8'b0000_1100) $error("left");
  if ((8'b0000_0011 <<< 2) !== 8'b0000_1100) $error("<<<");
  if ((U >> 8'bx) !== 8'bxxxx_xxxx) $error("x shift amount gives x");
  if ((8'd1 << -1) !== 8'd0) $error("a negative shift amount is a large unsigned one");
endmodule
