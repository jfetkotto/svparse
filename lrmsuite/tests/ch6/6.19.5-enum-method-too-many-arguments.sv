// lrm: 6.19.5.1
// expect: error
// kind: semantic
// error-line: 8
module m;
  typedef enum { A, B } e_t;
  e_t e, f;
  initial f = e.first(1);
endmodule
