// lrm: 18.5
// expect: error
// kind: syntax
module m;
  class C; rand int a; constraint c { a > 0; } : d endclass
endmodule
