// lrm: 6.19.1
// expect: error
// kind: semantic
// error-line: 6
module m;
  typedef enum { A = 2, B = 1, C } e_t;
endmodule
