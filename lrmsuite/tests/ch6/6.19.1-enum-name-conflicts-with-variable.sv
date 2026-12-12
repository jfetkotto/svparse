// lrm: 6.19.1 3.13
// expect: error
// kind: semantic
// error-line: 8
// Members are in the scope of the enum's declaration.
module m;
  int A;
  typedef enum { A, B } e_t;
endmodule
