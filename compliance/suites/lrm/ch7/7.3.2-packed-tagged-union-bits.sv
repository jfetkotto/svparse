// lrm: 7.3.2
// expect: pass
// The size of a packed tagged union is its tag bits plus the widest member;
// a void member counts as nothing (LRM 7.3.2).
module m;
  typedef union tagged packed { void Invalid; int Valid; } a_t;
  typedef union tagged packed { void A; void B; } b_t;
  typedef union tagged packed { int a; byte b; } c_t;
  typedef union tagged packed { int a; int b; int c; } e_t;
  typedef union tagged packed { void A; } h_t;
  typedef struct packed { bit [3:0] x; a_t u; } s_t;
  localparam int A = $bits(a_t);
  localparam int S = $bits(s_t);
  if ($bits(a_t) != 33) $error("a");
  if (A != 33) $error("a");
  if ($bits(b_t) != 1) $error("b");
  if ($bits(c_t) != 33) $error("c");
  if ($bits(e_t) != 34) $error("e");
  if ($bits(h_t) != 0) $error("h");
  if (S != 37) $error("s");
endmodule
