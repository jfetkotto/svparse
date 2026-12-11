// lrm: 27.5
// expect: error
// kind: semantic
module m;
  logic c;
  if (c) begin : g end
endmodule
