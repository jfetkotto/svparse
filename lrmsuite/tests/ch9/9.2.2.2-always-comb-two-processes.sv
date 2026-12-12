// lrm: 9.2.2.2
// expect: error
// kind: semantic
// error-line: 9
// A variable written by always_comb cannot be written by another process.
module m;
  logic a, y;
  always_comb y = a;
  always_comb y = ~a;
endmodule
