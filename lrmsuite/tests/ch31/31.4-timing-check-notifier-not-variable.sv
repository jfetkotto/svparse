// lrm: 31.6
// expect: error
// kind: semantic
// error-line: 7
module m (input d, clk);
  wire ntf;
  specify $setup(d, posedge clk, 1, ntf); endspecify
endmodule
