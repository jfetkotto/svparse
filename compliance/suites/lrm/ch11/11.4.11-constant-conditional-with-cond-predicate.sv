// lrm: 11.2.1 11.4.11
// expect: error
// kind: semantic
// error-line: 8
module m;
  localparam int C = 1;
  localparam int D = 1;
  localparam int P = C &&& D ? 1 : 2;
  int v;
  initial v = P;
endmodule
