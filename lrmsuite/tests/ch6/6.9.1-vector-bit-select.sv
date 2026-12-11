// lrm: 6.9.1 11.5.1
// expect: pass
module m;
  logic [7:0] v = 8'hA5;
  localparam logic [7:0] P = 8'hA5;
  if (P[0] !== 1'b1 || P[1] !== 1'b0 || P[7] !== 1'b1) $error("bit select");
  if (P[3:0] !== 4'h5) $error("part select");
  if (P[4 +: 4] !== 4'hA) $error("indexed part select up");
  if (P[7 -: 4] !== 4'hA) $error("indexed part select down");
endmodule
