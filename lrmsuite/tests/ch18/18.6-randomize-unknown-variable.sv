// lrm: 18.6.1
// expect: error
// kind: semantic
module m;
  class C; rand int a; endclass
  C c;
  initial void'(c.randomize(nosuch));
endmodule
