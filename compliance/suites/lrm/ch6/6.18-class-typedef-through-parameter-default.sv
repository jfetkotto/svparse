// lrm: 6.18 8.25 6.20.1
// expect: error
// kind: semantic
// error-line: 9, 10
// C#(i + 1) leaves W at its default, which needs the A of the next
// specialization.
module m;
  class C #(int i = 0,
            int W = $bits(C#(i + 1)::A));
    typedef logic [W : 0] A;
  endclass
  C#(2)::A x;
endmodule
