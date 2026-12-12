// lrm: 7.3.1
// expect: pass
// A soft packed union may have members of different widths.
module m;
  typedef union soft packed { logic [7:0] a; logic [3:0] b; } u_t;
  u_t u;
  if ($bits(u) != 8) $error("the union is as wide as its widest member");
endmodule
