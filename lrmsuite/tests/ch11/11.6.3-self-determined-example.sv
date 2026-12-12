// lrm: 11.6.3 11.6.1
// expect: pass
// In an assignment the sum takes the width of the 5-bit target, so the carry
// is kept; inside a concatenation it is self-determined at 4 bits and lost.
module m;
  localparam logic [3:0] A = 4'hF, B = 4'h1;
  localparam logic [4:0] SUM1 = A + B;
  localparam logic [4:0] SUM2 = {A + B};
  localparam logic [4:0] SUM3 = {1'b0, A} + B;
  if (SUM1 != 5'd16) $error("context-determined sum is %0d", SUM1);
  if (SUM2 != 5'd0) $error("self-determined sum is %0d", SUM2);
  if (SUM3 != 5'd16) $error("extended sum is %0d", SUM3);
endmodule
