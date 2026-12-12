// lrm: 6.19.5.3 6.19.5
// expect: pass
// next(N) steps N members on and wraps past the end.
module m;
  typedef enum { A, B, C, D } e_t;
  localparam e_t E = B;
  if (E.next() != C) $error("next");
  if (E.next(3) != A) $error("next wraps");
endmodule
