// lrm: 8.13
// expect: error
// kind: semantic
// error-line: 10
// A class whose base, named through a chain of typedefs, is the class itself.
module m;
  typedef class A;
  typedef A T1;
  typedef T1 T2;
  class A extends T2; endclass
  T2 h;
endmodule
