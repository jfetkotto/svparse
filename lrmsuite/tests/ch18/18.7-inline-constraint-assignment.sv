// lrm: 18.7
// expect: error
// kind: syntax
// error-line: 8
module m;
  class C; rand int a; endclass
  C c;
  initial void'(c.randomize() with { a = 1; });
endmodule
