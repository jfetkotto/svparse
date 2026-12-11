// lrm: 8.5
// expect: error
// kind: semantic
module m;
  class C; int a; endclass
  C c;
  initial c.b = 1;
endmodule
