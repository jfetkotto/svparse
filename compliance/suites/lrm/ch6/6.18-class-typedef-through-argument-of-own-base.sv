// lrm: 6.18 8.25 8.13
// expect: error
// kind: semantic
// error-line: 12
// The A of any C is the T of its base, which is the A of the next C.
module m;
  class B #(type T = int);
    typedef T A;
  endclass
  // B's A is what C gives it.
  class C #(int i = 0)
      extends B#(C#(i + 1)::A);
  endclass
  C#(2)::A x;
endmodule
