// lrm: 6.20
// expect: pass
module m;
  parameter P = 4;
  localparam L = P + 1;
  specparam S = 2;
  const int c = 3;
  logic [L-1:0] v;
endmodule
