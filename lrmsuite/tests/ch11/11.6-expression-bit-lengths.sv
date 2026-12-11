// lrm: 11.6 11.6.1
// expect: pass
module m;
  localparam logic [3:0] A = 4'hF;
  localparam logic [7:0] B = 8'h01;
  // The context is as wide as the widest operand and the target: the carry
  // out of a + b survives in a 5 bit result.
  localparam logic [4:0] S5 = A + A;
  localparam logic [3:0] S4 = A + A;
  if (S5 !== 5'd30) $error("context width %0d", S5);
  if (S4 !== 4'd14) $error("truncated");
  if (((A + A) >> 1) !== 4'd7) $error("self-determined shift operand is the width of A + A: 4 bits");
  if ({1'b0, A + A} !== 5'd14) $error("operands of a concatenation are self-determined");
endmodule
