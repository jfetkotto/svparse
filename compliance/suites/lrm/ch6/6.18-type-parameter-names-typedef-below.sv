// lrm: 6.18 6.20.3
// expect: error
// kind: semantic
// error-line: 6
module m;
  localparam type T = c_t;
  typedef int c_t;
  T x;
endmodule
