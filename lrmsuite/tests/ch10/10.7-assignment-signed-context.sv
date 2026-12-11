// lrm: 10.7 11.8
// expect: pass
// The signedness of the whole context decides how an operand extends.
module m;
  localparam logic signed [3:0] S = 4'sb1111;
  localparam logic [3:0] U = 4'b1111;
  localparam logic signed [7:0] X = S;
  localparam logic signed [7:0] Y = U;
  localparam logic [7:0] Z = S + 4'sd0;
  if (X !== 8'hFF) $error("signed to signed");
  if (Y !== 8'h0F) $error("unsigned to signed LHS");
  if (Z !== 8'hFF) $error("all operands signed, so the sum is signed and sign extends");
endmodule
