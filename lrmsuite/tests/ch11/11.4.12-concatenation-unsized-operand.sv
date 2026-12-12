// lrm: 11.4.12
// expect: error
// kind: semantic
// error-line: 8
// Every operand of a concatenation has a size.
module m;
  logic [31:0] v;
  initial v = {1, 2};
endmodule
