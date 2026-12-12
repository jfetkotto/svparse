// lrm: 6.19.2
// expect: pass
// "name[N]" makes N members name0..name(N-1); "name[M:N]" counts from M to N.
module m;
  typedef enum { A[3] } e1_t;
  typedef enum { B[2:4] } e2_t;
  typedef enum { C[3] = 10 } e3_t;
  typedef enum { D[4:2] } e4_t;
  typedef enum { E[2], F } e5_t;
  if (A0 != 0 || A1 != 1 || A2 != 2) $error("A");
  if (B2 != 0 || B3 != 1 || B4 != 2) $error("B");
  if (C0 != 10 || C1 != 11 || C2 != 12) $error("C");
  if (D4 != 0 || D3 != 1 || D2 != 2) $error("D");
  if (E0 != 0 || E1 != 1 || F != 2) $error("E");
endmodule
