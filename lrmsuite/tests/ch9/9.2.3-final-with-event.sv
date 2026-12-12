// lrm: 9.2.3
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic clk;
  final begin @(posedge clk); end
endmodule
