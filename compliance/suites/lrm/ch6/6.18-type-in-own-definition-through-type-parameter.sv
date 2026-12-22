// lrm: 6.18 6.20.3
// expect: error
// kind: semantic
// error-line: 7 8 9
module m;
  typedef c_t;
  localparam type T = c_t;
  typedef T q_t [$];
  typedef q_t c_t;
  c_t c;
endmodule
