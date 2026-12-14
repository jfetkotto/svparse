// lrm: 7.4.4
// expect: pass
// Packed dimensions come before the name, unpacked after; the rightmost
// unpacked dimension varies fastest.
module m;
  logic [3:0][7:0] p [2][3];
  int q [2][3][4];
  if ($bits(p) != 32 * 6) $error("bits");
  if ($dimensions(p) != 4) $error("p dimensions");
  if ($unpacked_dimensions(p) != 2) $error("unpacked dimensions");
  if ($size(q, 3) != 4) $error("third dimension");
  initial begin
    p[1][2] = 32'h1234_5678;
    p[1][2][3] = 8'h12;
    p[1][2][3][0] = 1'b1;
    q[1][2][3] = 5;
  end
endmodule
