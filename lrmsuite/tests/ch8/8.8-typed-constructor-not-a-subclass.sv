// lrm: 8.8
// expect: error
// kind: semantic
module m;
  class A; endclass
  class B; endclass
  A a;
  initial a = B::new;
endmodule
