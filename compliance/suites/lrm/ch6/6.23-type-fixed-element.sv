// lrm: 6.23
// expect: pass
// The index is not evaluated, and the array is fixed.
module m;
  int i;
  logic [5:0] rows[2];
  var type(rows[i]) v;
  if ($bits(v) != 6) $error("width");
endmodule
