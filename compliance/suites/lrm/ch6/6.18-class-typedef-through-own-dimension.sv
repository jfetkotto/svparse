// lrm: 6.18 8.25 20.6.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  class C #(int i = 0);
    typedef logic [$bits(C#(i + 1)::A) : 0] A;
  endclass
  C#(2)::A x;
endmodule
