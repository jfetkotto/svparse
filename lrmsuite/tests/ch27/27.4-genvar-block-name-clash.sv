// lrm: 27.4
// expect: error
// kind: semantic
// error-line: 7
module m;
  wire g;
  for (genvar i = 0; i < 2; i++) begin : g end
endmodule
