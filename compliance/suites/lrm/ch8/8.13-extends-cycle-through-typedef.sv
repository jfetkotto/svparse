// lrm: 8.13
// expect: error
// kind: semantic
// error-line: 9
// Two classes, each the base of the other, one named through a typedef of a
// forward declaration: the chain of bases leads back to the class.
typedef class B;
typedef B TB;
class A extends TB;
  int x;
endclass
class B extends A;
endclass
module m;
  A a;
  initial a = new;
endmodule
