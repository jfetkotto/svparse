// lrm: 6.18 8.23 8.25
// expect: error
// kind: semantic
// error-line: 11, 14
// The forward typedef lets each typedef name a member of the other class (LRM
// 8.23), but neither ever resolves to a data type. Both are part of the cycle.
module m;
  typedef class D;
  class C #(int i = 0);
    // a member of D of the same value
    typedef D#(i)::B A;
  endclass
  class D #(int i = 0);
    typedef C#(i)::A B;
  endclass
  C#(3)::A x;
endmodule
