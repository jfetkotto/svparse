// lrm: 10.9.1 6.18
// expect: error
// kind: semantic
// error-line: 6
module m;
  localparam int A [2] = '{c_t: 1, default: 0};
  typedef int c_t;
  c_t c;
endmodule
