// lrm: 8.27
// expect: pass
module m;
  typedef class B;
  class A; B b; endclass
  class B; A a; endclass
  typedef class C;
  C c;
  class C; endclass
endmodule
