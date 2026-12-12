// lrm: 7.4.2
// expect: pass
// An unpacked array has its dimension after the name, as a range or a size.
module m;
  int a [8];
  int b [0:7];
  int c [7:0];
  real d [4];
  string e [2][3];
  int f [2:5];
  if ($size(a) != 8 || $size(b) != 8 || $size(c) != 8 || $size(f) != 4) $error("sizes");
  if ($left(b) != 0 || $right(b) != 7) $error("ascending");
  if ($left(c) != 7 || $right(c) != 0) $error("descending");
  if ($size(e, 1) != 2 || $size(e, 2) != 3) $error("dimensions");
endmodule
