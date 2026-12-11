// lrm: 18.5.13
// expect: error
// kind: semantic
module m;
  class C; rand int a, b; constraint c { soft unique {a, b}; } endclass
endmodule
