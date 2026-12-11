// lrm: 18.9
// expect: error
// kind: semantic
module m;
  class C; rand int a; endclass
  C c;
  initial c.a.constraint_mode(0);
endmodule
