// lrm: 8.23
// expect: pass
module m;
  class C;
    typedef int myint;
    static int n = 1;
    localparam int P = 4;
    enum { X, Y } e;
    static function int f(); return n; endfunction
  endclass
  C::myint v;
  int x;
  initial begin
    x = C::n;
    x = C::f();
    x = C::P;
    x = C::X;
  end
endmodule
