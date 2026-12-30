// lrm: 27.4
// expect: error
// kind: semantic
// error-line: 6
module m;
  for (genvar i = 4; i > 0; i = (i == 2 ? 32'bx : i - 2)) begin : g end
endmodule
