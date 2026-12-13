// lrm: 10.6.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic [3:0] v;
  initial release v[2:1];
endmodule
