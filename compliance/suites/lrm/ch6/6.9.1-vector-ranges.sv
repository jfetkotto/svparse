// lrm: 6.9.1
// expect: pass
module m;
  logic [7:0] a;
  logic [0:7] b;
  wire [15:8] c;
  logic [-4:3] d;
  logic [3:0][7:0] e;
  if ($bits(a) != 8 || $bits(b) != 8 || $bits(c) != 8) $error("widths");
  if ($bits(d) != 8) $error("negative bound");
  if ($bits(e) != 32) $error("two packed dimensions");
  if ($left(a) != 7 || $right(a) != 0) $error("a bounds");
  if ($left(b) != 0 || $right(b) != 7) $error("b bounds");
endmodule
