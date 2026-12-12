// lrm: 31.5
// expect: error
// kind: syntax
// error-line: 6
module m (input d, clk);
  specify $setup(d, edge [22] clk, 1); endspecify
endmodule
