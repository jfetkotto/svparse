// lrm: 31.3
// expect: error
// kind: syntax
module m (input d, clk);
  specify $nosuchcheck(d, posedge clk, 1); endspecify
endmodule
