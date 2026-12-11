// lrm: 6.24.3
// expect: error
// kind: semantic
// The two sides must have the same number of bits.
module m;
  typedef struct { logic [3:0] a; logic [3:0] b; } s_t;
  localparam s_t S = '{a: 4'hA, b: 4'h5};
  localparam logic [15:0] V = 16'(S);
  localparam logic [11:0] W = s_t'(12'h123);
endmodule
