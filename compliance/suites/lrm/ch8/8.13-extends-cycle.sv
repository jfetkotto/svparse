// lrm: 8.13
// expect: error
// kind: semantic
// error-line: 7
module m;
  typedef class B;
  class A extends B; endclass
  class B extends A; endclass
endmodule
