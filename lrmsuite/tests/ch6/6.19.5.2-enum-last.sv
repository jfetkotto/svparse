// lrm: 6.19.5.2 6.19.5
// expect: pass
// last() is the last member.
module m;
  typedef enum { A, B, C, D } e_t;
  localparam e_t E = B;
  if (E.last() != D) $error("last");
endmodule
