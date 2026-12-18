// lrm: 12.7.1
// expect: error
// kind: syntax
// error-line: 7
// Each name after the first needs its own "= expression" too (Annex A.6.8).
module m;
  initial for (int i = 0, j; i < 1; i++) begin end
endmodule
