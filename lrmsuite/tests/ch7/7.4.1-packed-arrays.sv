// lrm: 7.4.1
// expect: pass
module m;
  logic [7:0] a;
  bit [3:0][7:0] b;
  logic [1:0][2:0][3:0] c;
  logic [0:7] d;
  if ($bits(b) != 32 || $bits(c) != 24) $error("widths");
  localparam bit [3:0][7:0] P = 32'hDEAD_BEEF;
  if (P[3] !== 8'hDE || P[0] !== 8'hEF) $error("element select");
  if (P[1][3:0] !== 4'hE) $error("part select of an element");
  if (P[2:1] !== 16'hADBE) $error("slice");
endmodule
