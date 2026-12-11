// lrm: 27.4
// expect: pass
module m;
  for (genvar i = 0; i < 0; i++) begin : g
    wire w;
  end
endmodule
