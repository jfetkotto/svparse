// lrm: 20.5 11.2.1
// expect: pass
module m;
  localparam logic [31:0] B = $shortrealtobits(1.0);
  localparam shortreal R = $bitstoshortreal(32'hc0200000);
  if (B !== 32'h3f800000 || R != -2.5) $error("shortreal conversion");
  if ($shortrealtobits(16777217.0) !== 32'h4b800000) $error("rounding");
  if ($shortrealtobits($bitstoshortreal(32'h80000000)) !== 32'h80000000)
    $error("negative zero");
  if ($shortrealtobits($bitstoshortreal(32'h00000001)) !== 32'h00000001)
    $error("smallest subnormal");
endmodule
