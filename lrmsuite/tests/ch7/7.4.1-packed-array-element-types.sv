// lrm: 7.4.1
// expect: pass
// A packed array is of bit, logic, reg, enum or another packed type.
module m;
  typedef enum logic [1:0] { A, B, C } e_t;
  typedef struct packed { logic x; logic y; } s_t;
  e_t [3:0] ea;
  s_t [1:0] sa;
  if ($bits(ea) != 8 || $bits(sa) != 4) $error("widths");
endmodule
