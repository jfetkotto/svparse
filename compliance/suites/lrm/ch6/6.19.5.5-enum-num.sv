// lrm: 6.19.5.5 6.19.5
// expect: pass
// num() is the number of members.
module m;
  typedef enum { A, B, C, D } e_t;
  localparam e_t E = B;
  if (E.num() != 4) $error("num");
endmodule
