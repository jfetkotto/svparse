// lrm: 6.19.3
// expect: error
// kind: semantic
// error-line: 10
module m;
  typedef enum { A, B } e1_t;
  typedef enum { C, D } e2_t;
  e1_t a;
  e2_t b;
  initial a = b;
endmodule
