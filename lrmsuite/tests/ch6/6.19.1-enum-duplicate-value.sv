// lrm: 6.19.1
// expect: error
// kind: semantic
// error-line: 6
module m;
  typedef enum { A = 1, B = 1 } e_t;
endmodule
