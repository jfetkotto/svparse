// lrm: 6.18 6.20.3 8.25
// expect: error
// kind: semantic
// error-line: 8
// Making C#(1) needs the default of T, which needs C#(1).
module m;
  class C #(int i = 0,
            type T = C#(1)::A);
    typedef int A;
  endclass
  C#(2)::A x;
endmodule
