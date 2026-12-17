// lrm: 6.7.1
// expect: error
// kind: semantic
// error-line: 8
// An unpacked array of nets has a fixed size, even when its elements are valid.
module m;
  typedef struct { logic a; } s_t;
  wire s_t w [$];
endmodule
