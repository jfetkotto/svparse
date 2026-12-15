// lrm: 18.8
// expect: error
// kind: semantic
// error-line: 8
module m;
  class C; rand int a; endclass
  C c;
  initial c.a.rand_mode = 1;
endmodule
