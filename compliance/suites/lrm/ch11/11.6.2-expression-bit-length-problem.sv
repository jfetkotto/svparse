// lrm: 11.6.2
// expect: pass
// LRM 11.6.2: a + b in an assignment to a wider target keeps the carry.
module m;
  localparam logic [15:0] A = 16'hFFFF;
  localparam logic [15:0] B = 16'h0001;
  localparam logic [16:0] SUM = A + B;
  localparam logic [15:0] NARROW = A + B;
  localparam logic [16:0] SHIFT = (A + B) >> 1;
  if (SUM !== 17'h10000) $error("sum %h", SUM);
  if (NARROW !== 16'h0000) $error("narrow");
  if (SHIFT !== 17'h08000) $error("shift %h", SHIFT);
endmodule
