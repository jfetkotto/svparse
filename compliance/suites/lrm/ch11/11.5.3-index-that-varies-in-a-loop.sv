// lrm: 11.5.3 6.5
// expect: error
// kind: semantic
// error-line: 10
// The index is no constant expression, so the longest static prefix of e[i] is e.
module top (input int n);
  logic [7:0] e;
  assign e[2] = 1;
  initial
    for (int i = 0; i < n; i++) e[i] = 0;
endmodule
