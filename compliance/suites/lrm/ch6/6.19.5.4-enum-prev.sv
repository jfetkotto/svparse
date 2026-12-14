// lrm: 6.19.5.4 6.19.5
// expect: pass
// prev(N) steps N members back and wraps past the start.
module m;
  typedef enum { A, B, C, D } e_t;
  localparam e_t E = B;
  if (E.prev() != A) $error("prev");
  if (E.prev(2) != D) $error("prev wraps");
endmodule
