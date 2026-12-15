// lrm: 20.8.1
// expect: pass
module m;
  localparam int N = 40;
  localparam int W = $clog2(N);
  logic [W-1:0] idx;
  if ($bits(idx) != 6) $error("%0d", $bits(idx));
endmodule
