// lrm: 31.3
// expect: error
// kind: semantic
// error-line: 7
module m (input d, clk);
  int lim;
  specify $setup(d, posedge clk, lim); endspecify
endmodule
