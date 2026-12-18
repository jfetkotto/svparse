// lrm: 7.4.5
// expect: error
// kind: semantic
// error-line: 10
// The width of a part select is a constant.
module m;
  logic [15:0] v;
  int w = 4;
  logic [3:0] r;
  initial r = v[w:0];
endmodule
