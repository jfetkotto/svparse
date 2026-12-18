// lrm: 12.7.1
// expect: error
// kind: syntax
// error-line: 7
// A for initialisation gives each variable it declares "= expression" (Annex A.6.8).
module m;
  initial for (int i; i < 1; i++) begin end
endmodule
