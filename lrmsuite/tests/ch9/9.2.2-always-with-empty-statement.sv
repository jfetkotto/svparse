// lrm: 9.2.2 A.6.2
// expect: error
// kind: syntax
// error-line: 7
// always_construct takes a statement, which cannot be the null statement.
module m;
  always_comb ;
endmodule
