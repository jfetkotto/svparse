// lrm: 27.4
// expect: error
// kind: semantic
module m;
  genvar i;
  for (i = 0; i < 2; i++) begin : g
    for (i = 0; i < 2; i++) begin : h end
  end
endmodule
