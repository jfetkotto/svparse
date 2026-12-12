// lrm: 18.5
// expect: error
// kind: semantic
// error-line: 6
module m;
  class C; rand int a; constraint c { a > 0; } constraint c { a < 5; } endclass
endmodule
