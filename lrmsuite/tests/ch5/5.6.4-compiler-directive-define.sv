// lrm: 5.6.4 22.5.1
// expect: pass
// A compiler directive starts with a backtick; its effect continues across
// files and modules until changed.
`define WIDTH 8
module m;
  logic [`WIDTH-1:0] v;
  if ($bits(v) != 8) $error("`WIDTH");
endmodule
module n;
  logic [`WIDTH-1:0] v;
  if ($bits(v) != 8) $error("`WIDTH again");
endmodule
