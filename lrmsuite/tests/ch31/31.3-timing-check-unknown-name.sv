// lrm: 31.3
// expect: error
// kind: syntax
// error-line: 6
module m (input d, clk);
  specify $nosuchcheck(d, posedge clk, 1); endspecify
endmodule
