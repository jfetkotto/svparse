// lrm: 18.5.3
// expect: error
// kind: syntax
module m;
  class C; rand int a; constraint c { a inside { 1 := 2 }; } endclass
endmodule
