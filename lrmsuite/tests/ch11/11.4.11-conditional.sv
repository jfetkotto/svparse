// lrm: 11.4.11
// expect: pass
module m;
  localparam logic [3:0] A = 4'b1100;
  localparam logic [3:0] B = 4'b1010;
  localparam logic C = 1'bx;
  if ((1 ? A : B) !== A || (0 ? A : B) !== B) $error("select");
  if ((C ? A : B) !== 4'b1xx0) $error("x condition merges bitwise");
  if ((1 ? 4'd1 : 8'd2) !== 8'd1) $error("result is the wider operand");
  if ((1 ? 1.5 : 2) != 1.5) $error("real result");
endmodule
