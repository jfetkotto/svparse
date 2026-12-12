// lrm: 18.8
// expect: error
// kind: semantic
// error-line: 8
module m;
  class C; int n; endclass
  C c;
  initial c.n.rand_mode(0);
endmodule
