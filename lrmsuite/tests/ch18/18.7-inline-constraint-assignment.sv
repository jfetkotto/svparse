// lrm: 18.7
// expect: error
// kind: semantic
module m;
  class C; rand int a; endclass
  C c;
  initial void'(c.randomize() with { a = 1; });
endmodule
