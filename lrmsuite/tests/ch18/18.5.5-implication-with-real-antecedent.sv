// lrm: 18.5.5
// expect: pass
// The antecedent of a constraint implication can be any integral or real
// expression.
module m;
  class C; real r; rand int b; constraint c { r -> b == 1; } endclass
endmodule
