// lrm: 8.13
// expect: error
// kind: semantic
module m;
  typedef class B;
  class A extends B; endclass
  class B extends A; endclass
endmodule
