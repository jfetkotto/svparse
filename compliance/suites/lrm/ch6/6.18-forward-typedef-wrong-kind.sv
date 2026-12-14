// lrm: 6.18
// expect: error
// kind: semantic
// error-line: 7 8
// A forward "typedef enum" must be completed by an enum.
module m;
  typedef enum e_t;
  typedef struct { int x; } e_t;
endmodule
