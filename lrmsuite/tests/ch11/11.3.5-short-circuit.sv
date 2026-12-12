// lrm: 11.3.5
// expect: pass
module m;
  int a [2];
  localparam int N = 0;
  localparam bit R = (N != 0) && (10 / N > 1);
  localparam bit S = (N == 0) || (10 / N > 1);
  localparam int T = (N == 0) ? 1 : 10 / N;
  if (R !== 0 || S !== 1 || T != 1) $error("short circuit");
endmodule
