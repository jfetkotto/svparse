// lrm: 11.3.4
// expect: pass
module m;
  localparam logic [3:0] X = 4'b1x0z;
  if ((X + 1) !== 32'bx) $error("arith with x gives all x");
  if ((X & 4'b0000) !== 4'b0000) $error("0 and x is 0");
  if ((X | 4'b1111) !== 4'b1111) $error("1 or x is 1");
  if ((X == X) !== 1'bx) $error("== with x is x");
  if ((X === X) !== 1'b1) $error("=== matches x");
  if ((^X) !== 1'bx) $error("reduction xor with x");
  if ((&4'b0xxx) !== 1'b0) $error("reduction and with a 0");
endmodule
