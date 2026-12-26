// lrm: 6.19 26.3 6.5
// expect: error
// kind: semantic
// error-line: 7
// Nothing else is called A, and a member is not declared yet in its own value.
module top;
  typedef enum {A = A + 1, B} t;
  t x;
endmodule
