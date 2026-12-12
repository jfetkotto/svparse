// lrm: 6.22.3 6.22.4
// expect: error
// kind: semantic
// error-line: 10
// The conversion works in one direction only.
module m;
  typedef enum { A, B } e_t;
  e_t e;
  int i = 1;
  initial e = i;
endmodule
