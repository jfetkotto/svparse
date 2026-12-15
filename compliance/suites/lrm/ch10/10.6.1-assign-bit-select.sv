// lrm: 10.6.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic [3:0] v;
  initial assign v[0] = 1;
endmodule
