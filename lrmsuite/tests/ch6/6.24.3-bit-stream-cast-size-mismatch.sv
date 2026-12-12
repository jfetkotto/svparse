// lrm: 6.24.3
// expect: error
// kind: semantic
// error-line: 8
// The two sides must have the same number of bits.
module m;
  typedef struct { logic [3:0] a; logic [3:0] b; } s_t;
  localparam s_t W = s_t'(12'h123);
endmodule
