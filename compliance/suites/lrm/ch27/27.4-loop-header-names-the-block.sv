// lrm: 27.4 23.9
// expect: error
// kind: semantic
// error-line: 8
// N is declared in the generate block, a scope of its own, which the header is
// not in.
module m;
  for (genvar i = 0; i < N; i++) begin : g
    localparam int N = 7;
    int x = N;
  end
endmodule
