// lrm: 6.18 8.25
// expect: error
// kind: semantic
// error-line: 11
// A typedef that is a member of another specialization of its own class is
// that same typedef again: the declaration of a type precedes any reference to
// it, and here no specialization ever gives A a type.
module m;
  class C #(int i = 0);
    // C#(1)::A is C#(1)::A, whatever i is.
    typedef C#(1)::A A;
  endclass
  C#(2)::A x;
endmodule
