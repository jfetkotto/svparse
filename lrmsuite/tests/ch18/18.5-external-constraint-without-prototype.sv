// lrm: 18.5.1
// expect: error
// kind: semantic
module m;
  class C; rand int a; endclass
  constraint C::c { a > 0; }
endmodule
