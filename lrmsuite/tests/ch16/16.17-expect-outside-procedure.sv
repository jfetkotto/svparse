// lrm: 16.17
// expect: error
// kind: syntax
// error-line: 6
module m (input logic clk, a);
  expect (@(posedge clk) a);
endmodule
