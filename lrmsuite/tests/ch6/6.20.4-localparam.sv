// lrm: 6.20.4
// expect: pass
module m #(parameter int W = 4);
  localparam int N = 2 ** W;
  localparam type T = logic [W-1:0];
  T v;
  if (N != 16) $error("N");
  if ($bits(v) != 4) $error("T");
endmodule
