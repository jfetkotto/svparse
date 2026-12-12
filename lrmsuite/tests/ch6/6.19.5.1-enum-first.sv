// lrm: 6.19.5.1 6.19.5
// expect: pass
// first() is the first member, whatever the value.
module m;
  typedef enum { A, B, C, D } e_t;
  localparam e_t E = B;
  if (E.first() != A) $error("first");
endmodule
