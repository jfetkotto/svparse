// lrm: 6.19
// expect: pass
// Members take 0, 1, 2 ... unless given a value, and then continue from it.
module m;
  typedef enum { A, B, C } e1_t;
  typedef enum { D = 5, E, F } e2_t;
  typedef enum { G, H = 10, I, J = 3, K } e3_t;
  if (A != 0 || B != 1 || C != 2) $error("e1");
  if (D != 5 || E != 6 || F != 7) $error("e2");
  if (G != 0 || H != 10 || I != 11 || J != 3 || K != 4) $error("e3");
endmodule
