// lrm: 12.6
// expect: error
// kind: semantic
// error-line: 8
module m;
  typedef union tagged { int I; } u_t;
  u_t u; int r;
  initial if (u matches tagged Q) r = 1;
endmodule
