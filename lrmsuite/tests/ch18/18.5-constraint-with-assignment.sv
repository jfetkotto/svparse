// lrm: 18.5
// expect: error
// kind: syntax
// error-line: 7
// A constraint holds expressions, not assignments.
module m;
  class C; rand int a; constraint c { a = 1; } endclass
endmodule
