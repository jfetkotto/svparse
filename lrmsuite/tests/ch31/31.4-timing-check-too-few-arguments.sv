// lrm: 31.3.1
// expect: error
// kind: semantic
module m (input d, clk);
  specify $setup(d, posedge clk); endspecify
endmodule
