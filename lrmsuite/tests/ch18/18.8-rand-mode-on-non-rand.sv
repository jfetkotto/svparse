// lrm: 18.8
// expect: error
// kind: semantic
module m;
  class C; int n; endclass
  C c;
  initial c.n.rand_mode(0);
endmodule
