// lrm: 5.10 10.9.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  typedef struct { int a; int b; } ab_t;
  ab_t s = '{a: 1, c: 2};
endmodule
