// lrm: 6.19.3
// expect: error
// kind: semantic
// error-line: 9
// An enum variable takes only a member of its own type, unless cast.
module m;
  typedef enum { A, B } e_t;
  e_t e;
  initial e = 1;
endmodule
