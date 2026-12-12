// lrm: 7.11 20.7
// expect: pass
module m;
  logic [7:0] v;
  int a [2:5];
  int b [4][3];
  logic [3:0][7:0] p [2];
  if ($left(v) != 7 || $right(v) != 0 || $low(v) != 0 || $high(v) != 7) $error("vector");
  if ($left(a) != 2 || $right(a) != 5 || $low(a) != 2 || $high(a) != 5) $error("ascending");
  if ($increment(v) != 1 || $increment(a) != -1) $error("increment");
  if ($size(v) != 8 || $size(a) != 4) $error("size");
  if ($size(b, 2) != 3) $error("size of dimension 2");
  if ($dimensions(p) != 3 || $unpacked_dimensions(p) != 1) $error("dimensions");
  if ($bits(p) != 64) $error("bits");
  if ($left(p, 2) != 3) $error("left of dimension 2");
  if ($high(p, 3) != 7) $error("high of dimension 3");
endmodule
