// lrm: 8.13
// expect: error
// kind: syntax
// error-line: 9
// A class extends one class.
module m;
  class A; endclass
  class B; endclass
  class C extends A, B; endclass
endmodule
