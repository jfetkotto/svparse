// lrm: 8.25 6.22.1
// expect: error
// kind: semantic
// error-line: 14
// A#(n) and A#(5) are one type in B#(5) and two in B#(6).
module m;
  class A #(int n = 1);
  endclass
  class B #(int n = 1);
    static A#(n) h;
    static A#(5) k;
    static function void f();
      // Wrong in B#(6).
      h = k;
    endfunction
  endclass
  B#(5) b;
  B#(6) c;
endmodule
