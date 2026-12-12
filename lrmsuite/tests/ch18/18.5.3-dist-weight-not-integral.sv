// lrm: 18.5.3
// expect: error
// kind: semantic
// error-line: 6
module m;
  class C; rand int a; constraint c { a dist { 1 := 1.5 }; } endclass
endmodule
