// lrm: 27.5
// expect: error
// kind: semantic
// error-line: 7
module m;
  if (1) begin : g end
  if (1) begin : g end
endmodule
