// lrm: 6.19.5.5
// expect: error
// kind: semantic
// error-line: 9
module m;
  typedef enum { A, B } e_t;
  e_t e;
  int n;
  initial n = e.num(1);
endmodule
