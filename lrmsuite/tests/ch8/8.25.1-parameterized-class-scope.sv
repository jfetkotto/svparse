// lrm: 8.25.1
// expect: pass
module m;
  class C #(type T = int, int N = 2);
    typedef T elem_t;
    static int count = N;
    static function int f(); return N; endfunction
  endclass
  C #(byte, 3)::elem_t v;
  int x;
  initial x = C #(byte, 3)::f();
  if ($bits(v) != 8) $error("scoped type");
endmodule
