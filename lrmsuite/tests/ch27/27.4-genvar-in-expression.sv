// lrm: 27.4
// expect: pass
module m;
  for (genvar i = 0; i < 4; i++) begin : g
    localparam int P = i * 2;
    wire [P:0] w;
    if (P != i * 2) $error("genvar value");
  end
endmodule
