// lrm: 6.22.5 8.14
// expect: error
// kind: semantic
module m;
  class C; endclass
  class D; endclass
  C c;
  D d;
  initial c = d;
endmodule
