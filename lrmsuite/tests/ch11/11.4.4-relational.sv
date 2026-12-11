// lrm: 11.4.4
// expect: pass
module m;
  localparam logic [3:0] X = 4'b1x00;
  if ((3 < 4) !== 1 || (3 >= 4) !== 0 || (4 <= 4) !== 1 || (4 > 5) !== 0) $error("basic");
  if ((X < 4'd1) !== 1'bx) $error("x operand gives x");
  if ((-1 < 0) !== 1) $error("signed compare");
  if ((32'hFFFFFFFF < 0) !== 0) $error("unsigned compare");
endmodule
