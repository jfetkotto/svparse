// lrm: 6.24.3
// expect: pass
// An unpacked type of known size converts to and from a bit vector by
// bit-stream casting.
module m;
  typedef struct { logic [3:0] a; logic [3:0] b; } s_t;
  typedef logic [7:0] byte_t;
  localparam s_t S = '{a: 4'hA, b: 4'h5};
  localparam byte_t V = byte_t'(S);
  if (V !== 8'hA5) $error("struct to vector");
  localparam s_t T = s_t'(8'h3C);
  if (T.a !== 4'h3 || T.b !== 4'hC) $error("vector to struct");
  localparam int A [2] = '{1, 2};
  localparam longint L = longint'(A);
  if (L !== 64'h0000_0001_0000_0002) $error("array to vector");
endmodule
