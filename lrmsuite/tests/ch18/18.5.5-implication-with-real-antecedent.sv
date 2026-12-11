// lrm: 18.5.5
// expect: error
// kind: semantic
module m;
  class C; real r; rand int b; constraint c { r -> b == 1; } endclass
endmodule
