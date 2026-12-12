// lrm: 31.3
// expect: error
// kind: semantic
// error-line: 6
module m (input d, clk);
  $setup(d, posedge clk, 1);
endmodule
