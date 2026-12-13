// lrm: 10.6.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic [3:0] v;
  initial force v[0] = 1;
endmodule
