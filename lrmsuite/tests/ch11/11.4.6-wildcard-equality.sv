// lrm: 11.4.6
// expect: pass
module m;
  localparam logic [3:0] X = 4'b1010;
  localparam logic [3:0] M = 4'b10xz;
  if ((X ==? M) !== 1'b1) $error("x and z in the right operand are wildcards");
  if ((X !=? M) !== 1'b0) $error("!=?");
  if ((4'b10x0 ==? 4'b1010) !== 1'bx) $error("x in the left is not a wildcard");
  if ((4'b0010 ==? M) !== 1'b0) $error("a known mismatch");
endmodule
