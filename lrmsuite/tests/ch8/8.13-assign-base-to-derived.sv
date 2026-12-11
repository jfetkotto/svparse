// lrm: 8.13 8.16
// expect: error
// kind: semantic
module m;
  class A; endclass
  class B extends A; endclass
  A a; B b;
  initial b = a;
endmodule
