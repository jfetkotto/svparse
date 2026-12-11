// lrm: 27.6
// expect: pass
module m;
  for (genvar i = 0; i < 2; i++) begin : g
    wire w;
  end
  wire r0 = g[0].w;
  wire r1 = g[1].w;
endmodule
