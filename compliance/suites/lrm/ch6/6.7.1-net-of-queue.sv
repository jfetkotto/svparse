// lrm: 6.7.1 A.2.4
// expect: error
// kind: syntax
// error-line: 8
// An unpacked array of nets has a fixed size, even when its elements are valid.
module m;
  typedef struct { logic a; } s_t;
  wire s_t w [$];
endmodule
