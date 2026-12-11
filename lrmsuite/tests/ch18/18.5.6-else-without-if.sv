// lrm: 18.5.6
// expect: error
// kind: syntax
module m;
  class C; rand int a; constraint c { else a == 1; } endclass
endmodule
