// lrm: 8.25 6.22.1
// expect: error
// kind: semantic
// error-line: 14
module m;
  class A #(int n = 1);
  endclass
  class B #(int n = 1);
    static A#(n) h;
  endclass
  B#(5) b;
  A#(6) x;
  // b.h is an A#(5).
  initial x = b.h;
endmodule
