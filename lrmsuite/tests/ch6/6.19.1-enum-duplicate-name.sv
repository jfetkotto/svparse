// lrm: 6.19.1
// expect: error
// kind: semantic
// error-line: 6
module m;
  typedef enum { A, B, A } e_t;
endmodule
