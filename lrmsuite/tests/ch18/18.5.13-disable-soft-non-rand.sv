// lrm: 18.5.13.2
// expect: error
// kind: semantic
module m;
  class C; int n; constraint c { disable soft n; } endclass
endmodule
