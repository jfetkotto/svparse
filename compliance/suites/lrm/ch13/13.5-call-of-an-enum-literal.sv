// lrm: 13.5
// expect: error
// kind: semantic
// error-line: 10
// A is an enum literal, not a function (Syntax 13-3).
module m;
  typedef enum {A, B} e_t;
  e_t e;
  int x;
  initial x = A(1) + e;
endmodule
