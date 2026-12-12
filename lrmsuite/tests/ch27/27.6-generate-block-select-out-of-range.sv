// lrm: 27.6
// expect: error
// kind: semantic
// error-line: 9
module m;
  for (genvar i = 0; i < 2; i++) begin : g
    wire w;
  end
  wire r = g[5].w;
endmodule
