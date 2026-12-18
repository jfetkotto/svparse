// lrm: 6.7.1
// expect: error
// kind: semantic
// error-line: 8
// Each member of an unpacked struct on a net is itself a valid net type.
module m;
  typedef struct { logic a; int i; } s_t;
  wire s_t w;
endmodule
