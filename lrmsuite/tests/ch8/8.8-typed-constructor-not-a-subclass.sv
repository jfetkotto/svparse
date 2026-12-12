// lrm: 8.8
// expect: error
// kind: semantic
// error-line: 9
module m;
  class A; endclass
  class B; endclass
  A a;
  initial a = B::new;
endmodule
