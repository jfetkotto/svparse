// lrm: 7.2.1
// expect: pass
// A packed struct is a vector: the first member is the most significant.
module m;
  typedef struct packed { logic [3:0] hi; logic [3:0] lo; } byte_t;
  localparam byte_t P = 8'hA5;
  if ($bits(byte_t) != 8) $error("bits");
  if (P.hi !== 4'hA || P.lo !== 4'h5) $error("members");
  if (P[7:4] !== 4'hA || P[0] !== 1'b1) $error("selects");
  if (P + 1 !== 8'hA6) $error("arithmetic");
endmodule
