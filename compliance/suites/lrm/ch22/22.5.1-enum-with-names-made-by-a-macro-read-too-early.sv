// lrm: 6.5 22.5.1 6.19
// expect: error
// kind: semantic
// error-line: 8
// The macro has X_B read X_A, which it declares after it.
`define STATES(N) typedef enum {N``_B = N``_A * 3, N``_A = 1} N``_t;
module top;
  `STATES(X)
  X_t v;
  initial v = X_B;
endmodule
