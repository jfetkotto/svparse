// lrm: 6.18
// expect: error
// kind: semantic
// error-line: 7
module m;
  typedef c_t;
  typedef c_t c_t [$];
  c_t q;
endmodule
