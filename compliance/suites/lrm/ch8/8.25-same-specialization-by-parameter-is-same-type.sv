// lrm: 8.25 6.22.1
// expect: pass
// "All matching specializations of a particular generic class shall represent
// the same type", also where one is written with a parameter of a class.
module m;
  class A #(int n = 1);
  endclass
  class B #(int n = 1);
    static A#(n) h;
    static function A#(n) g();
      return h;
    endfunction
  endclass
  A#(5) x;
  initial begin
    x = B#(5)::h;
    x = B#(5)::g();
    B#(5)::h = x;
  end
endmodule
