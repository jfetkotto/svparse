// lrm: 18.7.1
// expect: error
// kind: semantic
// error-line: 8
module m;
  class C; rand int a; endclass
  C c;
  initial void'(c.randomize() with { a < local::nosuch; });
endmodule
