// lrm: 31.3
// expect: error
// kind: semantic
module m (input d, clk);
  $setup(d, posedge clk, 1);
endmodule
