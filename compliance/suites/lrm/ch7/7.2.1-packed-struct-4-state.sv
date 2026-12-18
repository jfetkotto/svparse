// lrm: 7.2.1
// expect: pass
// If any member is 4-state the whole struct is.
module m;
  typedef struct packed { bit [3:0] a; logic [3:0] b; } s_t;
  localparam s_t S = 8'bxxxx_xxxx;
  if (S !== 8'bxxxx_xxxx) $error("4-state struct holds x");
endmodule
