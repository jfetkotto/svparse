// lrm: 9.2.3
// expect: error
// kind: semantic
module m;
  logic clk;
  final begin @(posedge clk); end
endmodule
