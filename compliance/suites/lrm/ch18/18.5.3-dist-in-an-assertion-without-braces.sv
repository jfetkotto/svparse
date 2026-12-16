// lrm: 18.5.3
// expect: error
// kind: syntax
// error-line: 7
// The distribution list is enclosed in braces.
module m(input clk, input req);
  assume property (@(posedge clk) req dist 1);
endmodule
