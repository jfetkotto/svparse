// lrm: 27.4 27.5 6.19 23.9
// expect: pass
// A generate header is not in the block it controls, so the names of an enum
// in one are declared in the scope around the construct.
module top;
  if ($bits(enum {A = 3, B}) == 32) begin : g1
    localparam int x = B;
    if (x != 4) $error("B = %0d", x);
  end
  for (genvar i = 0; i < $bits(enum logic [1:0] {C, D}); i++) begin : g2
    localparam int x = D + i;
    if (x != 1 + i) $error("D + i = %0d", x);
  end
  localparam int y = A + D;
  if (y != 4) $error("A + D = %0d", y);
endmodule
