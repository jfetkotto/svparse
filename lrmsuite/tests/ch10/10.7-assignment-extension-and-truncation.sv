// lrm: 10.7
// expect: pass
// The right side is extended with zeros or its sign, or truncated, to the
// width of the left.
module m;
  localparam logic [3:0] A = 8'hFF;
  localparam logic [7:0] B = 4'hF;
  localparam logic [7:0] C = 4'sb1111;
  localparam logic signed [7:0] D = 4'sb1111;
  localparam logic [7:0] E = 4'bx;
  if (A !== 4'hF) $error("truncate");
  if (B !== 8'h0F) $error("zero extend");
  if (C !== 8'hFF) $error("a signed RHS sign extends whatever the LHS is");
  if (D !== 8'hFF) $error("sign extend");
  if (E !== 8'b0000_xxxx) $error("a sized x value is zero extended as a whole");
endmodule
