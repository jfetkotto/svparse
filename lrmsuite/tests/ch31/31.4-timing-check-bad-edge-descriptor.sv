// lrm: 31.5
// expect: error
// kind: syntax
module m (input d, clk);
  specify $setup(d, edge [22] clk, 1); endspecify
endmodule
