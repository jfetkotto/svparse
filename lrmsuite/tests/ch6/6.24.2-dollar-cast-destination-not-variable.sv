// lrm: 6.24.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  typedef enum { A, B } e_t;
  initial void'($cast(A, 1));
endmodule
