// lrm: 11.5.1
// expect: error
// kind: semantic
// error-line: 9
module m;
  logic [15:0] v;
  int i;
  logic [3:0] r;
  initial r = v[i:0];
endmodule
