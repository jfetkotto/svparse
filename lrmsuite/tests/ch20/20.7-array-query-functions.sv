// lrm: 20.7 20.7.1
// expect: pass
module m;
  logic [7:0] v [3:0][2:5];
  if ($dimensions(v) != 3) $error("dimensions");
  if ($unpacked_dimensions(v) != 2) $error("unpacked");
  if ($left(v, 1) != 3 || $right(v, 1) != 0) $error("dim 1");
  if ($low(v, 2) != 2 || $high(v, 2) != 5) $error("dim 2");
  if ($size(v, 3) != 8) $error("dim 3");
  if ($increment(v, 1) != 1 || $increment(v, 2) != -1) $error("increment");
endmodule
