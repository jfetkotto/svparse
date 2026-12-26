// lrm: 6.19 6.18 7.4.2
// expect: pass
// The typedef names an array, and the members are constants of its elements'
// type.
module top;
  typedef enum {A, B = 6} t [2];
  localparam int k = B;
  t v;
  initial v[0] = A;
  if (k != 6) $error("B = %0d", k);
  if ($bits(B) != 32) $error("bits of B = %0d", $bits(B));
  if ($bits(v) != 64) $error("bits of v = %0d", $bits(v));
endmodule
