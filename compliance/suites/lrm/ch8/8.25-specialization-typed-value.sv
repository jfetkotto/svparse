// lrm: 8.25 6.20.2
// expect: pass
// A typed value parameter takes the value it is given converted to its type
// (6.20.2), so values written differently that convert to the same value give
// one specialization (8.25 b): 5, 3'd5 and 2 + 3 of an int parameter, and 1
// and 17 of a 4-bit one.
module m;
  class C #(int N = 1); int v = N; endclass
  class B #(bit [3:0] N = 1); int v = N; endclass
  C #(5) c5;
  C #(3'd5) c35;
  C #(2 + 3) cx;
  B #(1) b1;
  B #(17) b17;
  initial begin
    c35 = new; c5 = c35; cx = c5;
    b17 = new; b1 = b17;
  end
endmodule
