// lrm: 18.6.1
// expect: error
// kind: semantic
// error-line: 8
module m;
  class C; rand int a; endclass
  C c;
  initial void'(c.randomize(nosuch));
endmodule
