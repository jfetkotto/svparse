// lrm: 27.4
// expect: error
// kind: semantic
// error-line: 6
module m;
  for (genvar i = 'z; i > 0; i--) begin : g end
endmodule
