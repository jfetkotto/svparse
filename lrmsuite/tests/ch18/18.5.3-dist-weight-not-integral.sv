// lrm: 18.5.3
// expect: error
// kind: semantic
module m;
  class C; rand int a; constraint c { a dist { 1 := 1.5 }; } endclass
endmodule
