// lrm: 6.19.1
// expect: error
// kind: semantic
module m;
  typedef enum { A, B, A } e_t;
endmodule
