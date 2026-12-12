// lrm: 6.19.2
// expect: error
// kind: semantic
// error-line: 6
module m;
  typedef enum { A[0] } e_t;
endmodule
