// lrm: 11.6.1
// expect: pass
module m;
  localparam logic [3:0] A = 4'hF;
  localparam logic [7:0] R = 8'd3;
  // The shift amount is self-determined and does not widen the left operand.
  localparam logic [7:0] S = A << 4'd1;
  // The conditional's condition is self-determined.
  localparam logic [7:0] C = (A + A > 4'd15) ? 8'd1 : 8'd2;
  // A relational's operands are sized to each other, not to the context.
  localparam logic R1 = (A + A) > 5'd15;
  if (S !== 8'h1E) $error("shift %h", S);
  if (C !== 8'd2) $error("4 bit sum wraps: condition false");
  if (R1 !== 1'b1) $error("relational operands sized to each other");
endmodule
