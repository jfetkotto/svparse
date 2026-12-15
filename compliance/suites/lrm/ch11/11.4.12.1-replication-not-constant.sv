// lrm: 11.4.12.1
// expect: error
// kind: semantic
// error-line: 8
module m;
  int n;
  logic [7:0] v;
  initial v = {n{1'b1}};
endmodule
