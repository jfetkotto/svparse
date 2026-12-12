// lrm: 11.9
// expect: error
// kind: semantic
// error-line: 8
module m;
  typedef union tagged { int A; } u_t;
  u_t u;
  initial u = tagged B (1);
endmodule
