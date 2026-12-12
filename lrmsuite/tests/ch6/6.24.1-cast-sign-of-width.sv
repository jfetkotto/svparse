// lrm: 6.24.1
// expect: pass
// signed' and unsigned' keep the width of the operand.
module m;
  logic [7:0] u = 8'hFF;
  localparam logic [7:0] P = 8'hFF;
  if ($bits(signed'(P)) != 8) $error("width kept");
  if (signed'(P) != -1) $error("value is signed");
endmodule
