// lrm: 27.4
// expect: error
// kind: semantic
module m;
  for (genvar i = 0; i < 4; i = i) begin : g end
endmodule
