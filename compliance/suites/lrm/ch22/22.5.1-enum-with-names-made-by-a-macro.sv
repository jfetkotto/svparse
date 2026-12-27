// lrm: 22.5.1 6.19
// expect: pass
// Each value reads the member before it, all of them named by the macro.
`define STATES(N) typedef enum {N``_A = 1, N``_B = N``_A * 3 + 1, N``_C} N``_t;
module top;
  `STATES(X)
  `STATES(Y)
  X_t v;
  initial v = X_B;
  if (X_B != 4 || X_C != 5 || Y_C != 5) $error("wrong value");
endmodule
