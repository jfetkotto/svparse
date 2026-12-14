// lrm: 11.4.12.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic [7:0] v;
  initial v = {1'bx{1'b1}};
endmodule
