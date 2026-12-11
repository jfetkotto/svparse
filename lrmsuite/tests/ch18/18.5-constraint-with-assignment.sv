// lrm: 18.5
// expect: error
// kind: semantic
// A constraint holds expressions, not assignments.
module m;
  class C; rand int a; constraint c { a = 1; } endclass
endmodule
