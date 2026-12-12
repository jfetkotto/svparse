// lrm: 5.10 10.9.2
// expect: error
// kind: syntax
// error-line: 8
// Positional and named items cannot be mixed in one pattern.
module m;
  typedef struct { int a; int b; } ab_t;
  ab_t s = '{a: 1, 2};
endmodule
