// lrm: 27.5
// expect: error
// kind: semantic
// error-line: 6
module m;
  if (1) begin : g end : h
endmodule
