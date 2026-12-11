// lrm: 16.17
// expect: error
// kind: syntax
module m (input logic clk, a);
  expect (@(posedge clk) a);
endmodule
