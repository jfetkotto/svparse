// lrm: 8.12
// expect: error
// kind: semantic
// error-line: 9
module m;
  class A; endclass
  class B; endclass
  A a; B b;
  initial begin a = new; b = new a; end
endmodule
