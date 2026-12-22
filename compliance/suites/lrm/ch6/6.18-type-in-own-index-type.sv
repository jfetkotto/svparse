// lrm: 6.18 7.8
// expect: error
// kind: semantic
// error-line: 7 8
module m;
  typedef c_t;
  typedef int a_t [c_t];
  typedef a_t c_t;
  a_t a;
  c_t c;
endmodule
