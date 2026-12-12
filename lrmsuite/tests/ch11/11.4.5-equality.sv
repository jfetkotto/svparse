// lrm: 11.4.5
// expect: pass
module m;
  localparam logic [3:0] X = 4'b1x0z;
  localparam logic [3:0] Y = 4'b1x0z;
  if ((X == Y) !== 1'bx) $error("== with x");
  if ((X === Y) !== 1'b1) $error("===");
  if ((X !== 4'b1x00) !== 1'b1) $error("!==");
  if ((X != 4'b0000) !== 1'b1) $error("known difference decides");
  if ((4'd1 == 8'd1) !== 1'b1) $error("zero extend to compare");
  if ((4'sd1 == -1) !== 1'b0) $error("signed compare");
endmodule
