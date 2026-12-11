// lrm: 20.10.1
// expect: error
// kind: semantic
module m;
  localparam int N = 0;
  if (N == 0) $fatal(1, "N must not be 0");
endmodule
