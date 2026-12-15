// lrm: 10.6.2 6.6.7
// expect: error
// kind: semantic
// error-line: 8
module m;
  typedef logic [3:0] t;
  nettype t n_t;
  n_t n; initial force n[0] = 1;
endmodule
