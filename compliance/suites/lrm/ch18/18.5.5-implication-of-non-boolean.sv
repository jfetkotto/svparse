// lrm: 18.5.5
// expect: pass
// The antecedent is an integral expression, true if nonzero.
module m;
  class C; rand int a, b; constraint c { a -> b == 1; } endclass
endmodule
