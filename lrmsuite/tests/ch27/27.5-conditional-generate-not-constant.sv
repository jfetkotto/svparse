// lrm: 27.5
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic c;
  if (c) begin : g end
endmodule
